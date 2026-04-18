package server

import (
	"net/http"
	"os"
	"path/filepath"
)

// handleInstancePreopen lists and reads files from a writable preopen's
// host scratch dir. Only for Writable preopens — the read-only MapFS path
// carries no observable guest writes to look at anyway.
func (s *srv) handleInstancePreopen(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	inst, ok := s.instances.Get(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown instanceId")
		return
	}
	guest := r.URL.Query().Get("guest")
	if guest == "" {
		writeErr(w, http.StatusBadRequest, "guest query param is required")
		return
	}
	dirs := inst.HostDirs()
	hostDir, ok := dirs[guest]
	if !ok {
		writeErr(w, http.StatusNotFound, "no writable preopen at that guest path")
		return
	}

	entries, err := os.ReadDir(hostDir)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	files := map[string]string{}
	var total int64
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(hostDir, e.Name()))
		if err != nil {
			// skip the file with an error marker rather than failing the
			// whole listing — one unreadable file shouldn't hide the rest.
			files[e.Name()] = "(error: " + err.Error() + ")"
			continue
		}
		// Cap per-file size so a guest runaway write doesn't fill the
		// response. The cap matches memory/compile caps roughly.
		const perFileCap = 64 * 1024
		if len(data) > perFileCap {
			data = append(data[:perFileCap], []byte("\n...(truncated)")...)
		}
		files[e.Name()] = string(data)
		total += int64(len(data))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"guest":      guest,
		"files":      files,
		"totalBytes": total,
	})
}
