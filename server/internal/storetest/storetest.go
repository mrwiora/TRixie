// Package storetest runs tests against every storage backend.
package storetest

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"trixie/internal/store"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// ForEachBackend runs a test against SQLite and, if TRIXIE_TEST_DYNAMODB holds
// the endpoint of a DynamoDB Local, against DynamoDB.
func ForEachBackend(t *testing.T, test func(t *testing.T, s store.Store)) {
	t.Run("sqlite", func(t *testing.T) {
		t.Parallel()
		s, err := store.OpenSQLite(context.Background(), filepath.Join(t.TempDir(), "with space?.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		test(t, s)
	})
	t.Run("dynamodb", func(t *testing.T) {
		endpoint := os.Getenv("TRIXIE_TEST_DYNAMODB")
		if endpoint == "" {
			t.Skip("TRIXIE_TEST_DYNAMODB is not set")
		}
		t.Parallel()
		test(t, localDynamoDB(t, endpoint))
	})
}

func localDynamoDB(t *testing.T, endpoint string) store.Store {
	table := "test-" + rand.Text()
	client := dynamodb.New(dynamodb.Options{
		Region:       "local",
		BaseEndpoint: aws.String(endpoint),
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "local", SecretAccessKey: "local"}, nil
		}),
	})
	_, err := client.CreateTable(context.Background(), &dynamodb.CreateTableInput{
		TableName:   &table,
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return store.NewDynamoDB(client, table)
}
