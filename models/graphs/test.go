package graphs

import (
	"context"
	"errors"
	"gocms/app"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type ItemNode struct {
	ID   int
	Name string
}

func GetItemByName(name string) (*ItemNode, error) {
	ctx := context.Background()
	result, err := neo4j.ExecuteQuery(
		ctx,
		app.NeoDb,
		"MATCH (p:Item {name: $name}) RETURN p.id as id, p.name AS name",
		map[string]interface{}{"name": name},
		neo4j.EagerResultTransformer,
	)

	if err != nil {
		return nil, err
	}

	if len(result.Records) > 0 {
		id, ok1 := result.Records[0].Get("id")
		name, ok2 := result.Records[0].Get("name")

		if ok1 && ok2 {
			return &ItemNode{
				ID:   int(id.(uint64)),
				Name: name.(string),
			}, nil
		}
	}
	return nil, errors.New("No records found with name \"" + name + "\".")
}
