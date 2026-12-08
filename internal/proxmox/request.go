package proxmox

import (
	"fmt"
	"net/http"

	proxmox "github.com/starttoaster/go-proxmox"
	log "github.com/starttoaster/proxmox-exporter/internal/logger"
)

// requestScope describes what an API request is about, which decides how its failures are handled
type requestScope int

const (
	// scopeCluster requests read cluster-wide state that any healthy endpoint can serve.
	// Any failure is blamed on the endpoint, which is banned, and the next endpoint is tried.
	scopeCluster requestScope = iota

	// scopeNode requests target one node (/nodes/{node}/...), which the receiving endpoint
	// proxies to that node. If the endpoint answers with an API error, the target node is
	// most likely the problem (powered off, management interface down), not the endpoint:
	// the endpoint is not banned, and no other endpoint is tried, since each would proxy
	// to the same node. Only a transport error (no HTTP response) bans the endpoint.
	scopeNode
)

// doRequest makes a request with the first unbanned client that succeeds, banning clients that fail.
// desc names the requested data in errors, e.g. "node status".
func doRequest[T any](scope requestScope, desc string, fn func(*proxmox.Client) (*T, *http.Response, error)) (*T, error) {
	var lastErr error
	for clientName, c := range snapshotClients() {
		// Check if client was banned, skip if is
		if c.banned {
			continue
		}

		out, resp, err := fn(c.client)
		if err == nil {
			if out == nil {
				break
			}
			return out, nil
		}
		lastErr = err

		if scope == scopeNode && resp != nil {
			log.Logger.Debug("node-scoped request failed with an API response, not banning client", "name", clientName, "request", desc, "status", resp.StatusCode)
			return nil, err
		}

		banClient(clientName, c)
	}
	if lastErr != nil {
		return nil, lastErr
	}

	return nil, fmt.Errorf("request to get %s was not successful. It's possible all clients are banned", desc)
}
