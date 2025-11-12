package main

import (
	"os"
	"strconv"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

func Test_Port(t *testing.T) {
	godotenv.Load()
	portStr := os.Getenv("PORT")
	portInt, err := strconv.ParseInt(portStr, 0, 0)
	if err != nil {
		t.Fatal("Port not found", err)
	}

	assert.Equal(t, portInt, int64(8080))
}
