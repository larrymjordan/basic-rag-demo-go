package qdrant

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/larrymjordan/demorago"
	"github.com/qdrant/go-client/qdrant"
)

const collection = "demo"

// dummy documents to be
// used for the demo
var documents = []string{
	"My name is Max",
	"I like to eat pizza",
	"I like to play basketball",
	"I like to play football",
	"My name is Manuel",
}

// DemoDB is the vector database used
// for the demo. It stores embeddings and
// their corresponding documents.
type DemoDB struct {
	qc         *qdrant.Client
	vdim       uint64
	embeddings demorago.Embeddings
}

// NewDemoDB creates a new DemoDB.
// It initializes the vector database with
// the given vector dimension vdim and the
// embeddings for example documents.
func NewDemoDB(vdim uint64, embeddings demorago.Embeddings) (*DemoDB, error) {
	host := os.Getenv("DEMO_DB_HOST")
	port, _ := strconv.Atoi(os.Getenv("DEMO_DB_PORT"))

	qc, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})

	if err != nil {
		return nil, err
	}

	db := &DemoDB{
		qc:         qc,
		vdim:       vdim,
		embeddings: embeddings,
	}

	err = initdb(db)

	if err != nil {
		return nil, err
	}

	return db, nil
}

func initdb(db *DemoDB) error {
	ctx := context.Background()

	exists, err := db.qc.CollectionExists(ctx, collection)

	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	err = db.qc.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     db.vdim,
			Distance: qdrant.Distance_Cosine,
		}),
	})

	wait := true

	for i, doc := range documents {
		embeddings, _ := db.embeddings(ctx, doc)

		if len(embeddings) == 0 {
			log.Fatalf("Failed to generate embeddings for document: %v", doc)
			continue
		}

		db.qc.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: collection,
			Wait:           &wait,
			Points: []*qdrant.PointStruct{{
				Id:      qdrant.NewIDNum(uint64(i)),
				Vectors: qdrant.NewVectors(embeddings...),
				Payload: qdrant.NewValueMap(map[string]any{
					"document": doc,
				}),
			}},
		})
	}

	return nil
}

// Query queries the vector database for
// relevant passages to the given prompt.
// It returns a template string that can be
// used as a new prompt.
func (db *DemoDB) Query(ctx context.Context, prompt string) ([]string, error) {
	queryPrompt := fmt.Sprintf(
		"Represent this sentence for searching relevant passages: %s",
		prompt,
	)

	promptEmbeddings, err := db.embeddings(ctx, queryPrompt)

	if err != nil {
		return nil, err
	}

	limit := uint64(2)

	docs, err := db.qc.Query(context.Background(), &qdrant.QueryPoints{
		CollectionName: collection,
		Query:          qdrant.NewQuery(promptEmbeddings...),
		WithPayload:    qdrant.NewWithPayload(true),
		Limit:          &limit,
	})

	if err != nil {
		return nil, err
	}

	var matches []string
	for _, doc := range docs {
		matches = append(matches, "- "+doc.Payload["document"].GetStringValue())
	}

	return matches, nil
}

// Close closes the DemoDB.
func (db *DemoDB) Close() {
	if db.qc == nil {
		return
	}

	db.qc.Close()
}
