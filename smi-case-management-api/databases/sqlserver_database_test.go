package databases_test

import (
	"log"
	"testing"

	"smi-case-management-api/databases"

	"github.com/stretchr/testify/assert"
)

func TestNewSqlServer(t *testing.T) {
	db, err := databases.NewSqlServer()

	log.Println(err)

	assert.Nil(t, err, "Expected err to be nil")
	assert.NotNil(t, db, "Expected db object to be not nil")
}
