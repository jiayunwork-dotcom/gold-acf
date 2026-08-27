package archive

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Snapshot struct {
	Name     string `json:"name"`
	N        int    `json:"n"`
	Period   int    `json:"period"`
	ACFOK    bool   `json:"acf_ok"`
	CrossOK  bool   `json:"cross_ok"`
	Thrice   []int  `json:"thrice"`
	ACFSetG  []int  `json:"acf_gold"`
	CrossSet []int  `json:"cross"`
}

func WriteFile(path string, snap Snapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Snapshot, error) {
	var snap Snapshot
	b, err := os.ReadFile(path)
	if err != nil {
		return snap, err
	}
	if len(b) == 0 {
		return snap, fmt.Errorf("archive: empty snapshot")
	}
	if err := json.Unmarshal(b, &snap); err != nil {
		return snap, err
	}
	if snap.N < 3 {
		return snap, fmt.Errorf("archive: n too small")
	}
	return snap, nil
}

func (s Snapshot) Matches(other Snapshot) bool {
	if s.N != other.N || s.Period != other.Period {
		return false
	}
	if s.ACFOK != other.ACFOK || s.CrossOK != other.CrossOK {
		return false
	}
	if len(s.Thrice) != len(other.Thrice) {
		return false
	}
	for i := range s.Thrice {
		if s.Thrice[i] != other.Thrice[i] {
			return false
		}
	}
	return true
}
