package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/dashyridze/task-6/internal/db"
)

type rowTestDb struct {
	names       []string
	errExpected error
}

func TestGetNames(t *testing.T) {
	testTable := []rowTestDb{
		{
			names: []string{"Ivan", "Gena228"},
		},
		{
			names:       nil,
			errExpected: errors.New("expected error"),
		},
	}

	for i, row := range testTable {
		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		dbService := db.New(mockDB)

		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(mockDbRows(row.names)).
			WillReturnError(row.errExpected)
		mock.ExpectClose()

		names, err := dbService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, names, "row: %d", i)
		} else {
			require.NoError(t, err, "row: %d", i)
			require.Equal(t, row.names, names, "row: %d", i)
		}

		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

func mockDbRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}
	return rows
}
