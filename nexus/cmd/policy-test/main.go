package main
import (
	"fmt"
	"log"
	"reflect"

	"github.com/shreyaabaranwal/nexus/internal/policy"
)

func main() {
	// Test 1: direct parse, no cache — proves schema.go + parser.go work
	p, err := policy.ParseFile("configs/policies/example.toml")
	if err != nil {
		log.Fatalf("parse failed: %v", err)
	}
	fmt.Printf("parsed policy: %+v\n", p)

	// Test 2: through the cache — proves cache.go's Load + Get work
	cache := policy.NewCache()
	if err := cache.Load("workspace-test-1", "configs/policies/example.toml"); err != nil {
		log.Fatalf("cache load failed: %v", err)
	}
	cached, ok := cache.Get("workspace-test-1")
	if !ok {
		log.Fatal("expected policy in cache, got none")
	}
	fmt.Printf("cached policy matches parsed: %v\n", reflect.DeepEqual(cached, p))
	// Test 3: prove validation actually rejects bad values
	badTOML := []byte(`
[policy]
allow_commands = ["python"]
max_cpu_cores = 2
max_memory_mb = 999999
max_exec_time_s = 30
network_access = false
filesystem_root = "/workspace"
`)
	_, err = policy.Parse(badTOML)
	if err == nil {
		log.Fatal("expected validation to reject max_memory_mb=999999, but it passed")
	}
	fmt.Printf("validation correctly rejected bad policy: %v\n", err)
}