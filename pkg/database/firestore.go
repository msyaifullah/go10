package database

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"

	"loan-service/pkg/logger"
)

type FirestoreAdapter struct {
	client *firestore.Client
	logger *logger.Logger
}

func NewFirestoreAdapter(ctx context.Context, projectID string, credentialsFile string, logger *logger.Logger) (*FirestoreAdapter, error) {
	var opts []option.ClientOption
	if credentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(credentialsFile))
	}

	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID}, opts...)
	if err != nil {
		return nil, fmt.Errorf("error initializing firebase app: %w", err)
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, fmt.Errorf("error initializing firestore client: %w", err)
	}

	logger.Info("Successfully connected to firestore", map[string]interface{}{
		"project_id": projectID,
	})

	return &FirestoreAdapter{
		client: client,
		logger: logger,
	}, nil
}

// Close closes the firestore connection
func (f *FirestoreAdapter) Close() error {
	return f.client.Close()
}

// QueryCollection queries a normal Firestore collection
func (f *FirestoreAdapter) QueryCollection(ctx context.Context, collectionPath string, queryBuilder func(firestore.Query) firestore.Query) ([]*firestore.DocumentSnapshot, error) {
	start := time.Now()
	col := f.client.Collection(collectionPath)
	
	var q firestore.Query = col.Query
	if queryBuilder != nil {
		q = queryBuilder(q)
	}

	iter := q.Documents(ctx)
	defer iter.Stop()

	var docs []*firestore.DocumentSnapshot
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			f.logger.Error("Error querying collection", map[string]interface{}{
				"error":      err.Error(),
				"collection": collectionPath,
			})
			return nil, err
		}
		docs = append(docs, doc)
	}

	f.logger.Info("QueryCollection completed", map[string]interface{}{
		"collection": collectionPath,
		"count":      len(docs),
		"duration":   time.Since(start).String(),
	})

	return docs, nil
}

// QueryCollectionGroup queries a Firestore collection group
func (f *FirestoreAdapter) QueryCollectionGroup(ctx context.Context, collectionID string, queryBuilder func(firestore.Query) firestore.Query) ([]*firestore.DocumentSnapshot, error) {
	start := time.Now()
	colGroup := f.client.CollectionGroup(collectionID)
	
	var q firestore.Query = colGroup.Query
	if queryBuilder != nil {
		q = queryBuilder(q)
	}

	iter := q.Documents(ctx)
	defer iter.Stop()

	var docs []*firestore.DocumentSnapshot
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			f.logger.Error("Error querying collection group", map[string]interface{}{
				"error":           err.Error(),
				"collectionGroup": collectionID,
			})
			return nil, err
		}
		docs = append(docs, doc)
	}

	f.logger.Info("QueryCollectionGroup completed", map[string]interface{}{
		"collectionGroup": collectionID,
		"count":           len(docs),
		"duration":        time.Since(start).String(),
	})

	return docs, nil
}

// GetDocument fetches a single document by its full path
func (f *FirestoreAdapter) GetDocument(ctx context.Context, path string) (*firestore.DocumentSnapshot, error) {
	start := time.Now()
	docRef := f.client.Doc(path)

	docSnap, err := docRef.Get(ctx)
	if err != nil {
		f.logger.Error("Error getting document", map[string]interface{}{
			"error": err.Error(),
			"path":  path,
		})
		return nil, err
	}

	f.logger.Info("GetDocument completed", map[string]interface{}{
		"path":     path,
		"duration": time.Since(start).String(),
	})

	return docSnap, nil
}
