package db_test

import (
	"errors"
	"testing"

	"ahrameev.vladislav/task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type rowTestDb struct {
	names       []string
	errExpected error
}

var getNamesTestTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		names:       nil,
		errExpected: errors.New("db query: ExpectedError"),
	},
}

var getUniqueNamesTestTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		names:       nil,
		errExpected: errors.New("db query: ExpectedError"),
	},
}

func mockDbRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, row := range getNamesTestTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(mockDbRows(row.names)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetNames()

			if row.errExpected != nil {
				require.Error(t, err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, row := range getUniqueNamesTestTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(mockDbRows(row.names)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetUniqueNames()

			if row.errExpected != nil {
				require.Error(t, err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}
