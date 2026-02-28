package v1

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Migrations_CartItemAddonTableRemoved(t *testing.T) {
	require.NotNil(t, testDB)

	var relationName *string
	err := testDB.QueryRow(context.Background(), `SELECT to_regclass('public.cart_item_addon')::text`).Scan(&relationName)
	require.NoError(t, err)
	require.Nil(t, relationName)
}
