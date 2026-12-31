package invalidation_test

import (
	"fmt"

	inv "github.com/hbenslama/the-scaling-edge/p056-invalidation-cache"
)

func Example() {
	c := inv.New()
	c.Set("page:e42", "Jazz à Vienne, 20 h", "event:e42")
	c.Set("list:org-7", "3 concerts", "event:e41", "event:e42")
	c.Set("page:e43", "Nuits de Fourvière", "event:e43")

	fmt.Println("effacées :", c.OnChanged("event:e42"))
	_, ok := c.Get("page:e43")
	fmt.Println("page:e43 toujours là :", ok)
	fmt.Println("rejeu :", c.OnChanged("event:e42"))
	// Output:
	// effacées : 2
	// page:e43 toujours là : true
	// rejeu : 0
}
