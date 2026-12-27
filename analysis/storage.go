package analysis

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const MaxCacheBytes int64 = 256 << 20

var cacheFolder = regexp.MustCompile("^[a-f0-9]{64}$")

// Includes checkpoints and temporary files left by an abrupt shutdown.
var cacheReport = regexp.MustCompile(`^((analysis|(closer|comparisons|claims|timing)-v1-[a-f0-9]{64})(\.partial)?\.json|report-[0-9]+)$`)

// TrimCache removes only known regular report files in digest directories.
// Never follow directory symlinks or recursively remove a user directory.
func TrimCache(root string, limit int64) (int64, error) {
	type report struct {
		path     string
		size     int64
		modified time.Time
	}
	var files []report
	var total int64
	dirs, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	for _, dir := range dirs {
		if !dir.IsDir() || !cacheFolder.MatchString(dir.Name()) {
			continue
		}
		path := filepath.Join(root, dir.Name())
		entries, err := os.ReadDir(path)
		if err != nil {
			return 0, err
		}
		for _, e := range entries {
			if !cacheReport.MatchString(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				return 0, err
			}
			if !info.Mode().IsRegular() {
				continue
			}
			total += info.Size()
			files = append(files, report{filepath.Join(path, e.Name()), info.Size(), info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modified.Before(files[j].modified) })
	for _, f := range files {
		if total <= limit && limit != 0 {
			break
		}
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			return total, err
		}
		total -= f.size
		_ = os.Remove(filepath.Dir(f.path)) // only succeeds when empty
	}
	return total, nil
}
