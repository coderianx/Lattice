package models_test

import (
	"encoding/json"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateNewPostReq(t *testing.T) {
	t.Parallel()

	t.Run("marshals to the wire format", func(t *testing.T) {
		t.Parallel()

		payload, err := json.Marshal(models.CreateNewPostReq{
			Content: "hello lattice",
			Tags:    []string{"go", "intro"},
		})

		require.NoError(t, err)
		assert.Equal(
			t,
			`{"content":"hello lattice","tags":["go","intro"]}`,
			string(payload),
		)
	})

	t.Run("unmarshals from the wire format", func(t *testing.T) {
		t.Parallel()

		var got models.CreateNewPostReq

		err := json.Unmarshal(
			[]byte(`{"content":"hello lattice","tags":["go","intro"]}`),
			&got,
		)

		require.NoError(t, err)
		assert.Equal(t, "hello lattice", got.Content)
		assert.Equal(t, []string{"go", "intro"}, got.Tags)
	})

	t.Run("tags are optional", func(t *testing.T) {
		t.Parallel()

		var got models.CreateNewPostReq

		err := json.Unmarshal([]byte(`{"content":"hello lattice"}`), &got)

		require.NoError(t, err)
		assert.Equal(t, "hello lattice", got.Content)
		assert.Empty(t, got.Tags)
	})
}
