package gcp

import (
	"context"
	"log/slog"
	"os"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/pubsub/v2"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go/v4"
	firebaseAuth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

type GCP struct {
	auth          *firebaseAuth.Client
	firestore     *firestore.Client
	pubSub        *pubsub.Client
	storage       *storage.Client
	secretmanager *secretmanager.Client
}

func MustCreateClient(ctx context.Context, projectID string, _ ...option.ClientOption) *GCP {
	client, err := create(ctx, projectID)
	if err != nil {
		slog.Error("can't connect to gcp manifesto", "err", err)
		os.Exit(1)
	}
	return client
}

// Firestore returns the Firestore client
func (gcp *GCP) Firestore() *firestore.Client {
	return gcp.firestore
}

// Auth returns the Firebase Auth client
func (gcp *GCP) Auth() *firebaseAuth.Client {
	return gcp.auth
}

// Storage returns the GCS client
func (gcp *GCP) Storage() *storage.Client {
	return gcp.storage
}

// SecretManager returns the Secret Manager client
func (gcp *GCP) SecretManager() *secretmanager.Client {
	return gcp.secretmanager
}

// PubSub returns the PubSub client
func (gcp *GCP) PubSub() *pubsub.Client {
	return gcp.pubSub
}

func (gcp *GCP) Shutdown(_ context.Context) {
	slog.Info("shutting down connection to gcp services")

	_ = gcp.firestore.Close()
	slog.Info("closed connection to Firestore")

	_ = gcp.pubSub.Close()
	slog.Info("closed connection to Pubsub")

	_ = gcp.storage.Close()
	slog.Info("closed connection to GCS")

	_ = gcp.secretmanager.Close()
	slog.Info("closed connection to Secret Manager")
}

func create(ctx context.Context, projectID string, opts ...option.ClientOption) (*GCP, error) {
	slog.Info("Initiating connection to Firebase App manifesto")
	conf := &firebase.Config{ProjectID: projectID}
	app, err := firebase.NewApp(ctx, conf, opts...)
	if err != nil {
		return nil, err
	}

	slog.Info("Initiating connection to Firebase Authentication manifesto")
	auth, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}

	slog.Info("Initiating connection to Firebase Database manifesto")
	store, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	slog.Info("Initiating connection to PubSub manifesto")
	ps, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}

	slog.Info("Initiating connection to Storage manifesto")
	gcs, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	slog.Info("Initiating connection to Secret Manager manifesto")
	sm, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &GCP{
		auth:          auth,
		firestore:     store,
		pubSub:        ps,
		storage:       gcs,
		secretmanager: sm,
	}, nil
}
