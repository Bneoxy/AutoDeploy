package app

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Replace the original mapping rather than merging another exposed port.
func portOverride(services map[string][]map[string]any, port int) string {
	// A custom port on a frontend stack exposes only its frontend.
	var internal []string
	if len(services["frontend"]) == 1 {
		for name, ports := range services {
			if name != "frontend" && len(ports) > 0 {
				internal = append(internal, name)
			}
		}
		services = map[string][]map[string]any{"frontend": services["frontend"]}
	}
	var service string
	var mapping map[string]any
	const hint = "Custom ports require a single published TCP mapping. Keep Compose ports for multi-port stacks."
	for name, ports := range services {
		for _, m := range ports {
			must(mapping == nil && (m["protocol"] == nil || m["protocol"] == "tcp") && m["target"] != nil && !strings.Contains(fmt.Sprint(m["published"]), "-"), hint)
			service, mapping = name, m
		}
	}
	must(mapping != nil, hint)
	mapping["published"] = strconv.Itoa(port)
	data, e := json.Marshal([]map[string]any{mapping})
	check(e)
	result := fmt.Sprintf("services:\n  %q:\n    ports: !override %s\n", service, data)
	for _, name := range internal {
		result += fmt.Sprintf("  %q:\n    ports: !override []\n", name)
	}
	return result
}
