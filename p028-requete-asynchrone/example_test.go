package async_test

import (
	"fmt"
	"net/http/httptest"
	"time"

	"github.com/hbenslama/the-scaling-edge/p028-requete-asynchrone"
)

func Example() {
	finished := make(chan struct{})
	s := &async.Server{Work: func(id string) string {
		<-finished // l'export des ventes de la saison : 4 minutes
		return "https://exports.scena.io/" + id + ".csv"
	}}
	call := func(method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec
	}
	rec := call("POST", "/reports")
	fmt.Println(rec.Code, rec.Header().Get("Location"))
	fmt.Println(call("GET", "/reports/r1").Body)
	close(finished)
	for call("GET", "/reports/r1").Body.String() == `{"status":"running"}` {
		time.Sleep(time.Millisecond) // le client attend Retry-After
	}
	fmt.Println(call("GET", "/reports/r1").Body)
	// Output:
	// 202 /reports/r1
	// {"status":"running"}
	// {"status":"done","url":"https://exports.scena.io/r1.csv"}
}
