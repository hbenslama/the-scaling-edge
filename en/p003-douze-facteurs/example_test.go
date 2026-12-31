package twelve_test

import (
	"fmt"

	twelve "github.com/hbenslama/the-scaling-edge/en/p003-douze-facteurs"
)

// main() of a Scena service, reduced to the essentials:
//
//	cfg, err := twelve.Load(os.Getenv)
//	if err != nil { log.Fatal(err) }
//	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
//	defer stop()
//	l, _ := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
//	err = twelve.Serve(ctx, l, routes(cfg), cfg.Shutdown)
func Example() {
	env := map[string]string{"PORT": "9000", "DATABASE_URL": "postgres://db/scena"}
	cfg, err := twelve.Load(func(k string) string { return env[k] })
	fmt.Println(cfg.Port, cfg.Shutdown, err)
	// Output: 9000 20s <nil>
}
