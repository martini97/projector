package projector

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
)

type Project map[string]string
type Lookup map[string]Project
type ProjectorData struct {
	Projector Lookup `json:"projector"`
}

type Projector struct {
	data   ProjectorData
	config *ProjectorCfg
	fs     FileSystem
}

func (p *Projector) getProject(pwd string) (Project, bool) {
	if pwd == "" {
		pwd = p.config.Pwd
	}

	if p.data.Projector == nil {
		p.data.Projector = make(Lookup)
	}

	proj, ok := p.data.Projector[pwd]
	return proj, ok
}

func (p *Projector) GetValue(key string) (out string, found bool) {
	curr := p.config.Pwd
	prev := ""

	for {
		if proj, ok := p.getProject(curr); ok {
			if value, ok := proj[key]; ok {
				return value, true
			}
		}

		if curr == prev {
			return "", false
		}

		prev = curr
		curr = filepath.Dir(curr)
	}
}

func (p *Projector) SetValue(key string, value string) {
	pwd := p.config.Pwd

	if _, ok := p.getProject(pwd); !ok {
		p.data.Projector[pwd] = Project{}
	}

	p.data.Projector[pwd][key] = value
}

func (p *Projector) RemoveValue(key string) {
	if proj, ok := p.getProject(p.config.Pwd); ok {
		delete(proj, key)
	}
}

func (p *Projector) Save() error {
	slog.Debug("projector save", "p", p)
	dir := filepath.Dir(p.config.ConfigPath)
	if err := p.fs.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	bytes, err := json.MarshalIndent(p.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshall projector data: %v", err)
	}

	if err := p.fs.WriteFile(p.config.ConfigPath, bytes, 0644); err != nil {
		return fmt.Errorf("failed to write projector data to config: %v", err)
	}

	return nil
}

func defaultProjector(config *ProjectorCfg, fs FileSystem) *Projector {
	return &Projector{config: config, data: ProjectorData{}, fs: fs}
}

func FromConfig(config *ProjectorCfg, fs FileSystem) (*Projector, error) {
	if _, err := fs.Stat(config.ConfigPath); fs.IsNotExist(err) {
		return defaultProjector(config, fs), nil
	}

	bytes, err := fs.ReadFile(config.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read projector config at %s: %v", config.ConfigPath, err)
	}

	var data ProjectorData
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshall projector config at %s: %v", config.ConfigPath, err)
	}

	return &Projector{data: data, config: config, fs: fs}, nil
}
