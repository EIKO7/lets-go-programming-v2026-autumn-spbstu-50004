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
	errContains string
	scanError   bool
	rowsError   error
}

var getNamesTestTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		errContains: "db query",
	},
	{
		scanError:   true,
		errContains: "rows scanning",
	},
	{
		names:       []string{"Ivan", "Gena"},
		rowsError:   errors.New("ExpectedError"),
		errContains: "rows error",
	},
}

var getUniqueNamesTestTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		errContains: "db query",
	},
	{
		scanError:   true,
		errContains: "rows scanning",
	},
	{
		names:       []string{"Ivan", "Gena"},
		rowsError:   errors.New("ExpectedError"),
		errContains: "rows error",
	},
}

func mockDbRows(row rowTestDb) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	if row.scanError {
		rows.AddRow(nil)
		return rows
	}

	for _, name := range row.names {
		rows.AddRow(name)
	}

	if row.rowsError != nil {
		rows.RowError(len(row.names)-1, row.rowsError)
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

			expect := mock.ExpectQuery("SELECT name FROM users")

			if row.errContains == "db query" {
				expect.WillReturnError(errors.New("ExpectedError"))
			} else {
				expect.WillReturnRows(mockDbRows(row))
			}

			names, err := dbService.GetNames()

			if row.errContains != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), row.errContains)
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

			expect := mock.ExpectQuery("SELECT DISTINCT name FROM users")

			if row.errContains == "db query" {
				expect.WillReturnError(errors.New("ExpectedError"))
			} else {
				expect.WillReturnRows(mockDbRows(row))
			}

			names, err := dbService.GetUniqueNames()

			if row.errContains != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), row.errContains)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}
