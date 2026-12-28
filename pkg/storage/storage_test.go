package storage_test

import (
	"reflect"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/google/go-cmp/cmp"
	"github.com/matryer/is"

	"go.jlucktay.dev/rest-api/pkg/storage"
	"go.jlucktay.dev/rest-api/pkg/storage/inmemory"
	jramongo "go.jlucktay.dev/rest-api/pkg/storage/mongo"
	"go.jlucktay.dev/rest-api/test"
)

func TestStorage(t *testing.T) { //nolint:funlen
	testCases := map[string]func(*testing.T) storage.PaymentStorage{
		"In-memory storage (map); won't persist across app restarts": func(*testing.T) storage.PaymentStorage {
			return &inmemory.Storage{}
		},
		"Database storage (MongoDB); will persist across app restarts": func(t *testing.T) storage.PaymentStorage {
			purgeFn, cs := test.SetupDocker(t)
			t.Cleanup(purgeFn)

			return jramongo.New(
				jramongo.Option{Key: jramongo.Server, Value: cs},
				jramongo.Option{Key: jramongo.Database, Value: "test"},
				jramongo.Option{Key: jramongo.Collection, Value: "test-" + uuid.Must(uuid.NewV4()).String()},
			)
		},
	}

	for name, newStorage := range testCases {
		name, newStorage := name, newStorage // pin!

		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			tC := newStorage(t)

			t.Logf("Current implementation based on: %s", reflect.TypeOf(tC))
			is.NoErr(tC.Initialise())
			testPayment := storage.Payment{
				Amount: test.Amount,
				ChargesInformation: storage.ChargesInformation{
					SenderCharges: []storage.SenderCharges{
						{Amount: test.ChargeOne},
						{Amount: test.ChargeTwo},
						{Amount: test.ChargeThree},
					},
				},
				PaymentID: "test",
			}

			// C
			newID, errCreate := tC.Create(testPayment)
			is.NoErr(errCreate)
			_, errCreateAgain := tC.Create(testPayment)
			is.NoErr(errCreateAgain)

			// R
			// -> read single
			readSingle, errRead := tC.Read(newID)
			is.NoErr(errRead)
			if diff := cmp.Diff(testPayment, readSingle); diff != "" {
				t.Fatalf("Mismatch (-want +got):\n%s", diff)
			}

			// -> read multiple
			var opts storage.ReadAllOptions
			readMultiple, errReadAll := tC.ReadAll(opts)
			is.NoErr(errReadAll)
			is.Equal(len(readMultiple), 2) // expecting 2 records returned
			for _, actualPay := range readMultiple {
				if diff := cmp.Diff(testPayment, actualPay); diff != "" {
					t.Fatalf("Mismatch (-want +got):\n%s", diff)
				}
			}

			// U
			testPayment.Reference = "ref"
			is.NoErr(tC.Update(newID, testPayment))
			updatedPay, errUpdate := tC.Read(newID)
			is.NoErr(errUpdate)
			if diff := cmp.Diff(testPayment, updatedPay); diff != "" {
				t.Fatalf("Mismatch (-want +got):\n%s", diff)
			}

			// D
			is.NoErr(tC.Delete(newID))
			_, errDeleted := tC.Read(newID)
			is.Equal(errDeleted, &storage.NotFoundError{newID}) // expecting a NotFoundError

			// U after D
			errUpdateNonExistant := tC.Update(newID, testPayment)
			is.Equal(errUpdateNonExistant, &storage.NotFoundError{newID}) // expecting a NotFoundError

			// Cleanup
			is.NoErr(tC.Terminate(true))
		})
	}
}
