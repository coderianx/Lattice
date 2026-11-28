package models_test

import (
	"encoding/json"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateNewCommentReq(t *testing.T) {
	t.Parallel()

	t.Run("marshals to the wire format", func(t *testing.T) {
		t.Parallel()

		parentID := int64(42)

		payload, err := json.Marshal(models.CreateNewCommentReq{
			Content:         "hello lattice",
			ParentCommentID: &parentID,
		})

		require.NoError(t, err)
		assert.Equal(
			t,
			`{"content":"hello lattice","parent_comment_id":42}`,
			string(payload),
		)
	})

	t.Run("unmarshals from the wire format", func(t *testing.T) {
		t.Parallel()

		var got models.CreateNewCommentReq

		err := json.Unmarshal(
			[]byte(`{"content":"hello lattice","parent_comment_id":42}`),
			&got,
		)

		require.NoError(t, err)
		assert.Equal(t, "hello lattice", got.Content)
		require.NotNil(t, got.ParentCommentID)
		assert.Equal(t, int64(42), *got.ParentCommentID)
	})

	t.Run("parent comment id is optional", func(t *testing.T) {
		t.Parallel()

		var got models.CreateNewCommentReq

		err := json.Unmarshal([]byte(`{"content":"hello lattice"}`), &got)

		require.NoError(t, err)
		assert.Equal(t, "hello lattice", got.Content)
		assert.Nil(t, got.ParentCommentID)
	})
}
