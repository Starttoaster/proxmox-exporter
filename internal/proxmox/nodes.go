package proxmox

import (
	"fmt"
	"net/http"

	"github.com/patrickmn/go-cache"
	proxmox "github.com/starttoaster/go-proxmox"
	log "github.com/starttoaster/proxmox-exporter/internal/logger"
)

// GetNodeStatus returns a proxmox Node object or an error from the /nodes/%s/status endpoint
func GetNodeStatus(name string) (*proxmox.GetNodeStatusResponse, error) {
	// Chech cache
	var node *proxmox.GetNodeStatusResponse
	if x, found := cash.Get(fmt.Sprintf("GetNodeStatus_%s", name)); found {
		var ok bool
		node, ok = x.(*proxmox.GetNodeStatusResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetNodeStatus", "node", name)
			return node, nil
		}
	}

	// Make request if not found in cache
	node, err := doRequest(scopeNode, "node status", func(c *proxmox.Client) (*proxmox.GetNodeStatusResponse, *http.Response, error) {
		return c.Nodes.GetNodeStatus(name)
	})
	if err != nil {
		return nil, err
	}

	// Update cache
	cash.Set(fmt.Sprintf("GetNodeStatus_%s", name), node, cache.DefaultExpiration)

	return node, nil
}

// GetNodeDisksList returns the disks for a node
func GetNodeDisksList(name string) (*proxmox.GetNodeDisksListResponse, error) {
	// Chech cache
	var disks *proxmox.GetNodeDisksListResponse
	if x, found := cash.Get(fmt.Sprintf("GetNodeDisksList_%s", name)); found {
		var ok bool
		disks, ok = x.(*proxmox.GetNodeDisksListResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetNodeDisksList", "node", name)
			return disks, nil
		}
	}

	// Make request if not found in cache
	disks, err := doRequest(scopeNode, "node disks", func(c *proxmox.Client) (*proxmox.GetNodeDisksListResponse, *http.Response, error) {
		return c.Nodes.GetNodeDisksList(name)
	})
	if err != nil {
		return nil, err
	}

	// Update per-node cache since we have it
	cash.Set(fmt.Sprintf("GetNodeDisksList_%s", name), disks, cache.DefaultExpiration)

	return disks, nil
}

// GetNodeCertificatesInfo returns the certificates for a node
func GetNodeCertificatesInfo(name string) (*proxmox.GetNodeCertificatesInfoResponse, error) {
	// Chech cache
	var certs *proxmox.GetNodeCertificatesInfoResponse
	if x, found := cash.Get(fmt.Sprintf("GetNodeCertificatesInfo_%s", name)); found {
		var ok bool
		certs, ok = x.(*proxmox.GetNodeCertificatesInfoResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetNodeCertificatesInfo", "node", name)
			return certs, nil
		}
	}

	// Make request if not found in cache
	certs, err := doRequest(scopeNode, "node certificates", func(c *proxmox.Client) (*proxmox.GetNodeCertificatesInfoResponse, *http.Response, error) {
		return c.Nodes.GetNodeCertificatesInfo(name)
	})
	if err != nil {
		return nil, err
	}

	// Update per-node cache since we have it
	cash.Set(fmt.Sprintf("GetNodeCertificatesInfo_%s", name), certs, cache.DefaultExpiration)

	return certs, nil
}

// GetQemuSnapshots returns the snapshots for a VM
func GetQemuSnapshots(nodeName string, vmID int) (*proxmox.GetQemuSnapshotsResponse, error) {
	// Only using VM ID for the cache key because a VM/LXC can be migrated between cluster nodes in some storage configurations (like Ceph)
	cacheKey := fmt.Sprintf("GetQemuSnapshots_%d", vmID)

	// Chech cache
	var out *proxmox.GetQemuSnapshotsResponse
	if x, found := cash.Get(cacheKey); found {
		var ok bool
		out, ok = x.(*proxmox.GetQemuSnapshotsResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetQemuSnapshots", "node", nodeName, "vm_id", vmID)
			return out, nil
		}
	}

	// Make request if not found in cache
	out, err := doRequest(scopeNode, "qemu snapshots", func(c *proxmox.Client) (*proxmox.GetQemuSnapshotsResponse, *http.Response, error) {
		return c.Nodes.GetQemuSnapshots(nodeName, vmID)
	})
	if err != nil {
		return nil, err
	}

	// Update per-node cache since we have it
	cash.Set(cacheKey, out, cache.DefaultExpiration)

	return out, nil
}

// GetLxcSnapshots returns the snapshots for a LXC
func GetLxcSnapshots(nodeName string, vmID int) (*proxmox.GetLxcSnapshotsResponse, error) {
	// Only using VM ID for the cache key because a VM/LXC can be migrated between cluster nodes in some storage configurations (like Ceph)
	cacheKey := fmt.Sprintf("GetLxcSnapshots_%d", vmID)

	// Chech cache
	var out *proxmox.GetLxcSnapshotsResponse
	if x, found := cash.Get(cacheKey); found {
		var ok bool
		out, ok = x.(*proxmox.GetLxcSnapshotsResponse)
		if ok {
			log.Logger.Debug("proxmox request was found in cache for GetLxcSnapshots", "node", nodeName, "lxc_id", vmID)
			return out, nil
		}
	}

	// Make request if not found in cache
	out, err := doRequest(scopeNode, "LXC snapshots", func(c *proxmox.Client) (*proxmox.GetLxcSnapshotsResponse, *http.Response, error) {
		return c.Nodes.GetLxcSnapshots(nodeName, vmID)
	})
	if err != nil {
		return nil, err
	}

	// Update per-node cache since we have it
	cash.Set(cacheKey, out, cache.DefaultExpiration)

	return out, nil
}
