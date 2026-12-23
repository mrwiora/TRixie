package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type dynamoStore struct {
	client *dynamodb.Client
	table  string
}

// OpenDynamoDB uses the usual AWS configuration (environment, profile, role).
func OpenDynamoDB(ctx context.Context, table string) (Store, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}
	return NewDynamoDB(dynamodb.NewFromConfig(cfg), table), nil
}

func (s *dynamoStore) Close() error { return nil }

func str(value string) types.AttributeValue { return &types.AttributeValueMemberS{Value: value} }

func text(item map[string]types.AttributeValue, name string) string {
	if v, ok := item[name].(*types.AttributeValueMemberS); ok {
		return v.Value
	}
	return ""
}

func dynamoKey(key Key) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"PK": str(key.PK), "SK": str(key.SK)}
}

func (s *dynamoStore) Get(ctx context.Context, key Key) (Record, error) {
	out, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &s.table, Key: dynamoKey(key), ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return Record{}, err
	}
	if out.Item == nil {
		return Record{}, ErrNotFound
	}
	return Record{key, []byte(text(out.Item, "Data"))}, nil
}

func (s *dynamoStore) Query(ctx context.Context, pk, prefix string) ([]Record, error) {
	input := &dynamodb.QueryInput{
		TableName:                 &s.table,
		ConsistentRead:            aws.Bool(true),
		KeyConditionExpression:    aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":pk": str(pk)},
	}
	if prefix != "" {
		input.KeyConditionExpression = aws.String("PK = :pk AND begins_with(SK, :sk)")
		input.ExpressionAttributeValues[":sk"] = str(prefix)
	}
	var records []Record
	pages := dynamodb.NewQueryPaginator(s.client, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			records = append(records, Record{Key{pk, text(item, "SK")}, []byte(text(item, "Data"))})
		}
	}
	return records, nil
}

func (s *dynamoStore) Write(ctx context.Context, ops ...Op) error {
	items := make([]types.TransactWriteItem, len(ops))
	for i, op := range ops {
		var condition *string
		var names map[string]string
		var values map[string]types.AttributeValue
		switch op.If {
		case IfAbsent:
			condition = aws.String("attribute_not_exists(PK)")
		case IfUnchanged:
			condition = aws.String("#data = :old")
			names = map[string]string{"#data": "Data"}
			values = map[string]types.AttributeValue{":old": str(string(op.Old))}
		}
		if op.Data == nil {
			items[i].Delete = &types.Delete{
				TableName: &s.table, Key: dynamoKey(op.Key), ConditionExpression: condition,
				ExpressionAttributeNames: names, ExpressionAttributeValues: values,
			}
			continue
		}
		item := dynamoKey(op.Key)
		item["Data"] = str(string(op.Data))
		items[i].Put = &types.Put{
			TableName: &s.table, Item: item, ConditionExpression: condition,
			ExpressionAttributeNames: names, ExpressionAttributeValues: values,
		}
	}
	_, err := s.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items})
	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) {
		for _, reason := range canceled.CancellationReasons {
			switch aws.ToString(reason.Code) {
			case "ConditionalCheckFailed", "TransactionConflict":
				return ErrConflict
			}
		}
	}
	return err
}

func NewDynamoDB(client *dynamodb.Client, table string) Store {
	return &dynamoStore{client, table}
}
