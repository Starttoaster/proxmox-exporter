package proxmox

import (
	"errors"
	"fmt"
	"net"
	"net/http"

	proxmox "github.com/starttoaster/go-proxmox"
	log "github.com/starttoaster/proxmox-exporter/internal/logger"
)

// ErrNodeUnreachable marks a node-scoped request that failed because the endpoint could not reach the
// target node. Further requests for that node will most likely fail the same way.
var ErrNodeUnreachable = errors.New("node unreachable")

// IsNodeUnreachable reports whether err came from a node-scoped request whose target node could not be reached
func IsNodeUnreachable(err error) bool {
	return errors.Is(err, ErrNodeUnreachable)
}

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
	// to the same node. The same goes for a request that times out after connecting: the
	// endpoint is likely still waiting on the target node. Other transport errors (can't
	// connect, connection reset, TLS failure) ban the endpoint.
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

		if scope == scopeNode {
			if resp != nil {
				log.Logger.Debug("node-scoped request failed with an API response, not banning client", "name", clientName, "request", desc, "status", resp.StatusCode)
				// PVE answers 595/596 when it can't proxy the request to the target node
				if resp.StatusCode == 595 || resp.StatusCode == 596 {
					return nil, fmt.Errorf("%w: %w", ErrNodeUnreachable, err)
				}
				return nil, err
			}
			if isTimeout(err) && !isDialError(err) {
				log.Logger.Debug("node-scoped request timed out waiting for a response, not banning client", "name", clientName, "request", desc, "error", err)
				return nil, fmt.Errorf("%w: %w", ErrNodeUnreachable, err)
			}
		}

		banClient(clientName, c)
	}
	if lastErr != nil {
		return nil, lastErr
	}

	return nil, fmt.Errorf("request to get %s was not successful. It's possible all clients are banned", desc)
}

// isDialError reports whether err came from failing to connect to the endpoint
func isDialError(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

// isTimeout reports whether err is a timeout
func isTimeout(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
