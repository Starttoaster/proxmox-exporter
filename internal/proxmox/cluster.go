package proxmox

import (
	"net/http"

	"github.com/patrickmn/go-cache"
	proxmox "github.com/starttoaster/go-proxmox"
	log "github.com/starttoaster/proxmox-exporter/internal/logger"
)

// GetClusterStatus returns a proxmox GetClusterStatusResponse object or an error from the /cluster/status endpoint
func GetClusterStatus() (*proxmox.GetClusterStatusResponse, error) {
	// Chech cache
	var cluster *proxmox.GetClusterStatusResponse
	if x, found := cash.Get("GetClusterStatus"); found {
		var ok bool
		cluster, ok = x.(*proxmox.GetClusterStatusResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetClusterStatus")
			return cluster, nil
		}
	}

	// Make request if not found in cache
	cluster, err := doRequest(scopeCluster, "cluster status", func(c *proxmox.Client) (*proxmox.GetClusterStatusResponse, *http.Response, error) {
		return c.Cluster.GetClusterStatus()
	})
	if err != nil {
		return nil, err
	}

	// Update cache
	cash.Set("GetClusterStatus", cluster, cache.DefaultExpiration)

	return cluster, nil
}

// GetClusterResources returns a proxmox GetClusterResourcesResponse object or an error from the /cluster/resources endpoint
func GetClusterResources() (*proxmox.GetClusterResourcesResponse, error) {
	// Chech cache
	var resources *proxmox.GetClusterResourcesResponse
	if x, found := cash.Get("GetClusterResources"); found {
		var ok bool
		resources, ok = x.(*proxmox.GetClusterResourcesResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetClusterResources")
			return resources, nil
		}
	}

	// Make request if not found in cache
	resources, err := doRequest(scopeCluster, "cluster resources", func(c *proxmox.Client) (*proxmox.GetClusterResourcesResponse, *http.Response, error) {
		return c.Cluster.GetClusterResources()
	})
	if err != nil {
		return nil, err
	}

	// Update cache
	cash.Set("GetClusterResources", resources, cache.DefaultExpiration)

	return resources, nil
}
