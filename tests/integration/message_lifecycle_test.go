package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/solotonium/messagebox/internal/constant"
	"github.com/solotonium/messagebox/internal/model"
	"github.com/solotonium/messagebox/internal/repo"
	"github.com/solotonium/messagebox/internal/service"
	"google.golang.org/api/iterator"
)

func TestMessageServiceLifecycle(t *testing.T) {
	t.Log("starting Message lifecycle integration test")
	firestoreHost := os.Getenv("FIRESTORE_EMULATOR_HOST")
	if firestoreHost == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST not set; start the Firebase emulator suite first")
	}
	t.Logf("using Firestore emulator at %s", firestoreHost)

	projectID := os.Getenv("PROJECT_ID")
	if projectID == "" {
		projectID = "local-dev"
	}
	t.Logf("using project id %s", projectID)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		t.Fatalf("failed to create Firestore client: %v", err)
	}
	t.Cleanup(func() {
		if cerr := client.Close(); cerr != nil {
			t.Errorf("failed to close Firestore client: %v", cerr)
		}
	})

	t.Log("clearing Message collection for a clean slate")
	if err := purgeCollection(ctx, client, "Message"); err != nil {
		t.Fatalf("failed to purge Message collection: %v", err)
	}

	svc := service.New(client)

	msg := &model.Message{
		Body: "Integration test message",
		Tag:  "integration-suite",
	}
	const creator = "integration-tester"

	t.Log("creating Message")
	if err := svc.CreateMessage(ctx, msg, creator); err != nil {
		t.Fatalf("CreateMessage failed: %v", err)
	}

	t.Logf("Message created with id %s", msg.ID)

	if msg.ID == "" {
		t.Fatal("CreateMessage did not set an ID on the message")
	}
	if msg.CreatedBy != creator {
		t.Fatalf("expected CreatedBy to be %q, got %q", creator, msg.CreatedBy)
	}

	t.Logf("fetching message %s", msg.ID)
	stored, err := svc.GetMessage(ctx, msg.ID)
	if err != nil {
		t.Fatalf("GetMessage failed: %v", err)
	}

	if stored.Body != msg.Body {
		t.Fatalf("expected Body %q, got %q", msg.Body, stored.Body)
	}
	if stored.State != constants.MessageStateActive {
		t.Fatalf("expected State %q, got %q", constants.MessageStateActive, stored.State)
	}

	filters := repo.Filters{
		Tag:       msg.Tag,
		State:     constants.MessageStateActive,
		CreatedBy: creator,
		Limit:     10,
	}

	t.Logf("listing messages with filters: %+v", filters)
	list, err := svc.ListMessages(ctx, filters)
	if err != nil {
		t.Fatalf("ListMessages failed: %v", err)
	}

	if len(list) != 1 {
		t.Fatalf("expected 1 message, got %d", len(list))
	}
	if list[0].ID != msg.ID {
		t.Fatalf("expected message ID %q, got %q", msg.ID, list[0].ID)
	}

	const deleter = "integration-cleanup"
	t.Logf("soft deleting message %s", msg.ID)
	if err := svc.DeleteMessage(ctx, msg.ID, deleter); err != nil {
		t.Fatalf("DeleteMessage failed: %v", err)
	}

	t.Logf("fetching message %s after delete", msg.ID)
	deleted, err := svc.GetMessage(ctx, msg.ID)
	if err != nil {
		t.Fatalf("GetMessage after delete failed: %v", err)
	}
	if deleted.State != constants.MessageStateArchived {
		t.Fatalf("expected archived state after delete, got %q", deleted.State)
	}
	filters.State = constants.MessageStateActive
	t.Log("listing messages with State=Active to ensure deletion hides the record")
	active, err := svc.ListMessages(ctx, filters)
	if err != nil {
		t.Fatalf("ListMessages for active state failed: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected active messages to be filtered out, got %d", len(active))
	}

	filters.State = constants.MessageStateArchived
	t.Log("listing messages with State=Archived to ensure the record is discoverable")
	archived, err := svc.ListMessages(ctx, filters)
	if err != nil {
		t.Fatalf("ListMessages for archived state failed: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != msg.ID {
		t.Fatalf("expected archived list to contain message %q, got %+v", msg.ID, archived)
	}

	t.Logf("integration test completed successfully for message %s", msg.ID)
}

func purgeCollection(ctx context.Context, client *firestore.Client, collection string) error {
	iter := client.Collection(collection).Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := doc.Ref.Delete(ctx); err != nil {
			return err
		}
	}
}
