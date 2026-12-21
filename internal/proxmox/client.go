package proxmox

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
	log "github.com/starttoaster/proxmox-exporter/internal/logger"

	proxmox "github.com/starttoaster/go-proxmox"
)

var (
	// ClusterName gets populated with the proxmox cluster's cluster name on clustered PVE instances
	ClusterName string

	clients     map[string]wrappedClient
	clientsMu   sync.RWMutex
	banDuration = time.Duration(1 * time.Minute)
	cash        *cache.Cache
)

type wrappedClient struct {
	client      *proxmox.Client
	banned      bool
	bannedUntil time.Time
}

// Init constructs a proxmox API client for this package taking in a token.
// timeout bounds each API request, so an unreachable endpoint or node can't stall a scrape.
func Init(endpoints []string, tokenID, token string, tlsVerify bool, timeout time.Duration) error {
	// Fail early if endpoints slice is 0 length
	if len(endpoints) == 0 {
		return fmt.Errorf("no Proxmox API endpoints supplied")
	}
	if timeout <= 0 {
		return fmt.Errorf("proxmox API timeout must be greater than 0, got %s", timeout)
	}

	httpClient := newHTTPClient(tlsVerify, timeout)

	// Make and init proxmox client map
	newClients := make(map[string]wrappedClient)
	for _, endpoint := range endpoints {
		// Parse URL for hostname
		parsedURL, err := url.Parse(endpoint)
		if err != nil {
			return fmt.Errorf("error parsing URL: \"%s\"", err)
		}
		hostname := parsedURL.Hostname()

		// Create API client
		log.Logger.Debug("Creating Proxmox client", "endpoint", endpoint, "hostname", hostname)
		c, err := proxmox.NewClient(tokenID, token,
			proxmox.WithBaseURL(endpoint),
			proxmox.WithHTTPClient(httpClient),
		)
		if err != nil {
			return fmt.Errorf("error creating API client for exporter: %w", err)
		}

		// Add client to map
		newClients[hostname] = wrappedClient{
			client: c,
		}
	}

	clientsMu.Lock()
	clients = newClients
	clientsMu.Unlock()

	// init cache -- at longest, cache will live for 29 seconds
	// which should ensure metrics are updated if scraping in 30 second intervals
	// TODO should cache lifespan and cache expiration intervals be user configurable?
	cash = cache.New(24*time.Second, 5*time.Second)

	// Maintain client bans
	go refreshClientBans()

	retrieveClusterName()

	return nil
}

// newHTTPClient builds the HTTP client shared by all Proxmox API clients.
//
// timeout bounds a whole request. Connecting gets half of it, so a dial that fails surfaces as a dial
// error (an unreachable endpoint) rather than as the overall timeout (an endpoint that is slow to
// answer, e.g. because it is waiting on another node). doRequest treats the two differently.
func newHTTPClient(tlsInsecure bool, timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout:   timeout / 2,
		KeepAlive: 30 * time.Second,
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: dialer.DialContext,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: tlsInsecure,
				MinVersion:         tls.VersionTLS13,
			},
		},
	}
}

func retrieveClusterName() {
	// Retrieve cluster status -- if clustered
	clusterStatus, err := GetClusterStatus()
	if err != nil {
		return
	}

	// Exit if no data returned
	if len(clusterStatus.Data) == 0 {
		return
	}

	// Parse out cluster name
	for _, cluster := range clusterStatus.Data {
		if strings.EqualFold(cluster.Type, "cluster") {
			ClusterName = cluster.Name
			break
		}
	}
	if ClusterName != "" {
		log.Logger.Info("discovered PVE cluster", "cluster", ClusterName)
	}
}

// snapshotClients returns a copy of the client map, so callers can iterate it
// and make (slow) API requests without holding the lock
func snapshotClients() map[string]wrappedClient {
	clientsMu.RLock()
	defer clientsMu.RUnlock()

	out := make(map[string]wrappedClient, len(clients))
	for name, c := range clients {
		out[name] = c
	}
	return out
}

// refreshClientBans iterates over the configured clients and checks if their ban is still valid over time
func refreshClientBans() {
	for {
		// Loop through clients from client map
		for name, c := range snapshotClients() {
			// Check if the client is banned -- if banned we need to check if the client's banUntil time has expired
			if c.banned && time.Now().After(c.bannedUntil) {
				// If the ban expired, make a request, see if it succeeds, and unban it if successful. Increase the ban timer if not
				_, _, err := c.client.Nodes.GetNodes()
				if err == nil {
					// Unban client - request successful
					log.Logger.Debug("unbanning client, test request successful", "name", name)
					unbanClient(name, c)
					continue
				} else {
					// Re-up ban timer - request failed
					log.Logger.Debug("re-upping ban on client, test request failed", "name", name, "error", err)
					banClient(name, c)
					continue
				}
			}
		}

		time.Sleep(5 * time.Second)
	}
}

// banClient bans a client for the defined duration
func banClient(name string, c wrappedClient) {
	log.Logger.Debug("banning client", "name", name, "duration", banDuration)
	clientsMu.Lock()
	defer clientsMu.Unlock()
	clients[name] = wrappedClient{
		client:      c.client,
		banned:      true,
		bannedUntil: time.Now().Add(banDuration),
	}
}

// unbanClient lifts a client's ban
func unbanClient(name string, c wrappedClient) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	clients[name] = wrappedClient{
		client: c.client,
	}
}
