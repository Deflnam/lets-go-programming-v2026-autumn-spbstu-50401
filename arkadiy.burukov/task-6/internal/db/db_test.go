package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Deflnam/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsFailed  = errors.New("rows failed")
)

type dbTestCase struct {
	name          string
	setupMock     func(sqlMock sqlmock.Sqlmock)
	expectedNames []string
	expectedErr   error
	errSubstring  string
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	query := "SELECT name FROM users"

	testCases := []dbTestCase{
		{
			name: "success multiple names",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob")
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: []string{"Alice", "Bob"},
			expectedErr:   nil,
			errSubstring:  "",
		},
		{
			name: "success empty result",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   nil,
			errSubstring:  "",
		},
		{
			name: "query error",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				sqlMock.ExpectQuery(query).WillReturnError(errQueryFailed)
			},
			expectedNames: nil,
			expectedErr:   errQueryFailed,
			errSubstring:  "db query",
		},
		{
			name: "scan error on null value",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   nil,
			errSubstring:  "rows scanning",
		},
		{
			name: "rows iteration error",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					RowError(0, errRowsFailed)
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   errRowsFailed,
			errSubstring:  "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() { _ = mockDB.Close() }()

			testCase.setupMock(sqlMock)

			service := db.New(mockDB)
			names, queryErr := service.GetNames()

			if testCase.errSubstring != "" {
				require.Error(t, queryErr)
				require.ErrorContains(t, queryErr, testCase.errSubstring)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, queryErr, testCase.expectedErr)
				}

				require.Nil(t, names)
				require.NoError(t, sqlMock.ExpectationsWereMet())

				return
			}

			require.NoError(t, queryErr)
			require.Equal(t, testCase.expectedNames, names)
			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	query := "SELECT DISTINCT name FROM users"

	testCases := []dbTestCase{
		{
			name: "success unique names",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Charlie")
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: []string{"Alice", "Charlie"},
			expectedErr:   nil,
			errSubstring:  "",
		},
		{
			name: "success empty result",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   nil,
			errSubstring:  "",
		},
		{
			name: "query error",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				sqlMock.ExpectQuery(query).WillReturnError(errQueryFailed)
			},
			expectedNames: nil,
			expectedErr:   errQueryFailed,
			errSubstring:  "db query",
		},
		{
			name: "scan error on null value",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   nil,
			errSubstring:  "rows scanning",
		},
		{
			name: "rows iteration error",
			setupMock: func(sqlMock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					RowError(0, errRowsFailed)
				sqlMock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedNames: nil,
			expectedErr:   errRowsFailed,
			errSubstring:  "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() { _ = mockDB.Close() }()

			testCase.setupMock(sqlMock)

			service := db.New(mockDB)
			values, queryErr := service.GetUniqueNames()

			if testCase.errSubstring != "" {
				require.Error(t, queryErr)
				require.ErrorContains(t, queryErr, testCase.errSubstring)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, queryErr, testCase.expectedErr)
				}

				require.Nil(t, values)
				require.NoError(t, sqlMock.ExpectationsWereMet())

				return
			}

			require.NoError(t, queryErr)
			require.Equal(t, testCase.expectedNames, values)
			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}
