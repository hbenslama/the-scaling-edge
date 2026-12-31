package invalidation_test

import (
	"fmt"

	inv "github.com/hbenslama/the-scaling-edge/en/p056-invalidation-cache"
)

func Example() {
	c := inv.New()
	c.Set("page:e42", "Jazz à Vienne, 8 pm", "event:e42")
	c.Set("list:org-7", "3 concerts", "event:e41", "event:e42")
	c.Set("page:e43", "Nuits de Fourvière", "event:e43")

	fmt.Println("cleared:", c.OnChanged("event:e42"))
	_, ok := c.Get("page:e43")
	fmt.Println("page:e43 still there:", ok)
	fmt.Println("replay:", c.OnChanged("event:e42"))
	// Output:
	// cleared: 2
	// page:e43 still there: true
	// replay: 0
}
