package keep

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/atomic"
)

// MaxKeptBytes is NFR-STORE-001: the kept edition, pictures included, stays
// under 50 MiB.
const MaxKeptBytes = 50 << 20

// ErrNoRoom refuses to keep what would take the store to MaxKeptBytes.
var ErrNoRoom = errors.New("no room left for it on the tablet")

// keepPicture writes a picture's body to path if the store stays under its
// limit with it.
func (s Store) keepPicture(path string, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	size, err := s.Size()
	if err != nil {
		return err
	}
	if size+int64(len(body)) >= MaxKeptBytes {
		return fmt.Errorf("%w: %d bytes beside the %d kept", ErrNoRoom, len(body), size)
	}
	return atomic.Write(path, body)
}

// keepEdition writes the edition file, then removes each kept picture that is
// not offered or that the edition's stories leave no room for. Stories that
// take all the room by themselves are refused, the last edition left as it
// was.
func (s Store) keepEdition(body []byte, offered map[string]bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(body) >= MaxKeptBytes {
		return fmt.Errorf("%w: %d bytes of stories", ErrNoRoom, len(body))
	}
	if err := atomic.Write(filepath.Join(s.dir, editionFile), body); err != nil {
		return err
	}
	return s.prune(offered, MaxKeptBytes-int64(len(body)))
}

// prune removes each kept picture whose name is not offered, then any that
// would take the pictures left to room. No pictures yet is nothing to remove.
func (s Store) prune(offered map[string]bool, room int64) error {
	entries, err := os.ReadDir(filepath.Join(s.dir, picturesDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failed []error
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			failed = append(failed, err)
			continue
		}
		if offered[e.Name()] && info.Size() < room {
			room -= info.Size()
			continue
		}
		failed = append(failed, os.Remove(filepath.Join(s.dir, picturesDir, e.Name())))
	}
	return errors.Join(failed...)
}

// Size is the bytes the kept edition takes on the tablet (NFR-STORE-001);
// none when nothing is kept yet.
func (s Store) Size() (int64, error) {
	var total int64
	err := filepath.WalkDir(s.dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return total, nil
	}
	return total, err
}
