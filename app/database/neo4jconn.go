package db

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type NeoConfig struct {
	UserName string
	Password string
	Host     string
	Port     int
	DbName   string
	ctx      context.Context
}

var NeoDb neo4j.DriverWithContext

func InitNeo(C NeoConfig) neo4j.DriverWithContext {
	ctx := context.Background()
	// Initialize the database connection
	Neo4j, err := neo4j.NewDriverWithContext("bolt://localhost:7687", neo4j.BasicAuth(C.UserName, C.Password, "nil")) //.Open("mysql", dataSourceName)

	if err != nil {
		//panic(err)
		println("Neo4j connection couldn't be established.")
	}

	// Verify connectivity immediately to catch basic connection errors
	if err = Neo4j.VerifyConnectivity(ctx); err != nil {
		//panic(err)
		println("Error verifying Neo4j connection.")
	}
	NeoDb = Neo4j
	return NeoDb
}
