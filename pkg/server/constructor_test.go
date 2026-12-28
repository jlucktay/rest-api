package server_test

import (
	"reflect"
	"testing"

	"github.com/matryer/is"

	"go.jlucktay.dev/rest-api/pkg/server"
	"go.jlucktay.dev/rest-api/pkg/storage"
	"go.jlucktay.dev/rest-api/pkg/storage/inmemory"
	jramongo "go.jlucktay.dev/rest-api/pkg/storage/mongo"
	"go.jlucktay.dev/rest-api/test"
)

func TestNew(t *testing.T) {
	testCases := map[string]struct {
		st       server.StorageType
		expected storage.PaymentStorage
	}{
		"In-memory storage (map); won't persist across app restarts": {
			st:       server.InMemory,
			expected: &inmemory.Storage{},
		},
		"Database storage (MongoDB); will persist across app restarts": {
			st:       server.Mongo,
			expected: &jramongo.Storage{},
		},
	}

	for name, tC := range testCases {
		name, tC := name, tC // pin!

		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			var s *server.Server
			if tC.st == server.Mongo {
				purgeFn, cs := test.SetupDocker(t)
				defer purgeFn()

				s = server.New(tC.st, true, cs)
			} else {
				s = server.New(tC.st, true)
			}
			is.Equal(reflect.TypeOf(s.Storage), reflect.TypeOf(tC.expected)) // wrong storage type
		})
	}
}
