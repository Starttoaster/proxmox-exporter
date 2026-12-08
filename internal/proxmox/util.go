package proxmox

// GetBannedClientCount returns the number of banned clients
func GetBannedClientCount() int {
	clientsMu.RLock()
	defer clientsMu.RUnlock()

	var count int
	for _, c := range clients {
		if c.banned {
			count++
		}
	}
	return count
}

// GetUnbannedClientCount returns the number of unbanned clients
func GetUnbannedClientCount() int {
	clientsMu.RLock()
	defer clientsMu.RUnlock()

	var count int
	for _, c := range clients {
		if !c.banned {
			count++
		}
	}
	return count
}
