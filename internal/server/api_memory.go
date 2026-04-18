package server

import (
	"encoding/base64"
	"net/http"
	"strconv"
)

// handleInstanceMemory reads a byte range from the instance's linear memory.
// The whole page that backs the reactor pane is the same memory the guest's
// Go runtime and user code are using — there is no separation. Capped at a
// few KB per request to keep the frontend responsive.
const memoryReadCap = 4096

func (s *srv) handleInstanceMemory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	inst, ok := s.instances.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown instanceId")
		return
	}
	offset, err := parseUint32Query(r, "offset", 0)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	length, err := parseUint32Query(r, "length", 256)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if length > memoryReadCap {
		length = memoryReadCap
	}

	data, ok := inst.ReadMemory(offset, length)
	if !ok {
		writeErr(w, http.StatusUnprocessableEntity, "read out of range")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"offset":    offset,
		"length":    uint32(len(data)),
		"totalSize": inst.MemorySize(),
		"bytesB64":  base64.StdEncoding.EncodeToString(data),
	})
}

func parseUint32Query(r *http.Request, key string, def uint32) (uint32, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(n), nil
}
