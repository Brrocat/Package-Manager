package types

import "encoding/json"

type Target struct {
	Path    string
	Exclude string
}

func (t *Target) UnmarshalJSON(data []byte) error {
	// Сначала пробуем использовать как строку
	var path string
	if err := json.Unmarshal(data, &path); err == nil {
		t.Path = path
		return nil
	}

	// Теперь как объект
	var obj struct {
		Path    string `json:"path"`
		Exclude string `json:"exclude,omitempty"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	t.Path = obj.Path
	t.Exclude = obj.Exclude
	return nil
}

type PacketDependency struct {
	Name string `json:"name"`
	Ver  string `json:"ver,omitempty"`
}

type PacketConfig struct {
	Name    string             `json:"name"`
	Ver     string             `json:"ver"`
	Targets []Target           `json:"targets"`
	Packets []PacketDependency `json:"packets,omitempty"`
}
