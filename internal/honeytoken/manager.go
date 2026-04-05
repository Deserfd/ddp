package honeytoken

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Deserfd/ddp/internal/config"
	"github.com/Deserfd/ddp/internal/model"
)

type Manager struct {
	cfg config.Config
}

func NewManager(cfg config.Config) *Manager {
	return &Manager{cfg: cfg}
}

type PlaceRequest struct {
	Type     string
	Path     string
	Content  string
	Target   string
	Name     string
	Password string
	URL      string
	Login    string
}

func (m *Manager) Place(req PlaceRequest) (model.Honeytoken, error) {
	switch {
	case req.Type == model.TokenTypeFile:
		return m.placeFile(req)
	case req.Type == model.TokenTypeCredential && req.Target == model.TargetRegistry:
		return m.placeRegistry(req)
	case req.Type == model.TokenTypeCredential && req.Target == model.TargetBrowser:
		return m.placeBrowserCredential(req)
	default:
		return model.Honeytoken{}, fmt.Errorf("unsupported honeytoken type %q with target %q", req.Type, req.Target)
	}
}

func (m *Manager) Check(token model.Honeytoken) model.CheckResult {
	switch {
	case token.Type == model.TokenTypeFile:
		return m.checkFile(token)
	case token.Type == model.TokenTypeCredential && token.Target == model.TargetRegistry:
		return m.checkRegistry(token)
	case token.Type == model.TokenTypeCredential && token.Target == model.TargetBrowser:
		return m.checkBrowserCredential(token)
	default:
		return model.CheckResult{
			Token: token,
			Err:   fmt.Errorf("unsupported honeytoken type %q with target %q", token.Type, token.Target),
		}
	}
}

func (m *Manager) placeFile(req PlaceRequest) (model.Honeytoken, error) {
	if req.Path == "" {
		return model.Honeytoken{}, fmt.Errorf("flag --path is required for type=file")
	}

	if err := os.MkdirAll(filepath.Dir(req.Path), 0o755); err != nil {
		return model.Honeytoken{}, fmt.Errorf("create parent directory: %w", err)
	}

	if err := os.WriteFile(req.Path, []byte(req.Content), 0o600); err != nil {
		return model.Honeytoken{}, fmt.Errorf("write honeytoken file: %w", err)
	}

	info, err := os.Stat(req.Path)
	if err != nil {
		return model.Honeytoken{}, fmt.Errorf("stat honeytoken file: %w", err)
	}

	now := time.Now().UTC()
	mtime := info.ModTime().UTC()

	return model.Honeytoken{
		Type:           model.TokenTypeFile,
		Target:         "",
		Name:           filepath.Base(req.Path),
		Path:           req.Path,
		ContentHash:    hashString(req.Content),
		CreatedAt:      now,
		UpdatedAt:      now,
		Status:         model.StatusArmed,
		LastKnownMTime: &mtime,
	}, nil
}

func (m *Manager) placeRegistry(req PlaceRequest) (model.Honeytoken, error) {
	if req.Name == "" {
		return model.Honeytoken{}, fmt.Errorf("flag --name is required for credential target=registry")
	}

	if req.Password == "" {
		return model.Honeytoken{}, fmt.Errorf("flag --password is required for credential target=registry")
	}

	filename := sanitizeFileName(req.Name) + ".regmock"
	markerPath := filepath.Join(m.cfg.MockRegistryDir, filename)
	content := fmt.Sprintf("name=%s\npassword=%s\n", req.Name, req.Password)

	if err := os.WriteFile(markerPath, []byte(content), 0o600); err != nil {
		return model.Honeytoken{}, fmt.Errorf("write registry marker: %w", err)
	}

	info, err := os.Stat(markerPath)
	if err != nil {
		return model.Honeytoken{}, fmt.Errorf("stat registry marker: %w", err)
	}

	now := time.Now().UTC()
	mtime := info.ModTime().UTC()

	return model.Honeytoken{
		Type:           model.TokenTypeCredential,
		Target:         model.TargetRegistry,
		Name:           req.Name,
		Path:           markerPath,
		ContentHash:    hashString(content),
		Password:       req.Password,
		CreatedAt:      now,
		UpdatedAt:      now,
		Status:         model.StatusArmed,
		LastKnownMTime: &mtime,
		Notes:          "linux/mock registry marker",
	}, nil
}

func (m *Manager) placeBrowserCredential(req PlaceRequest) (model.Honeytoken, error) {
	if req.URL == "" {
		return model.Honeytoken{}, fmt.Errorf("flag --url is required for credential target=browser")
	}

	if req.Login == "" {
		return model.Honeytoken{}, fmt.Errorf("flag --login is required for credential target=browser")
	}

	filename := sanitizeFileName(req.URL+"_"+req.Login) + ".browsercred"
	markerPath := filepath.Join(m.cfg.BrowserMarkersDir, filename)
	content := fmt.Sprintf("url=%s\nlogin=%s\n", req.URL, req.Login)

	if err := os.WriteFile(markerPath, []byte(content), 0o600); err != nil {
		return model.Honeytoken{}, fmt.Errorf("write browser credential marker: %w", err)
	}

	info, err := os.Stat(markerPath)
	if err != nil {
		return model.Honeytoken{}, fmt.Errorf("stat browser credential marker: %w", err)
	}

	atime, err := readAccessTime(info)
	if err != nil {
		return model.Honeytoken{}, fmt.Errorf("read browser marker atime: %w", err)
	}

	now := time.Now().UTC()

	return model.Honeytoken{
		Type:           model.TokenTypeCredential,
		Target:         model.TargetBrowser,
		Name:           req.Login,
		Path:           markerPath,
		URL:            req.URL,
		Login:          req.Login,
		CreatedAt:      now,
		UpdatedAt:      now,
		Status:         model.StatusArmed,
		LastKnownATime: atime,
		Notes:          "browser credential marker",
	}, nil
}

func (m *Manager) checkFile(token model.Honeytoken) model.CheckResult {
	now := time.Now().UTC()
	token.LastCheckAt = &now
	token.UpdatedAt = now
	previousStatus := token.Status
	previousMTime := token.LastKnownMTime

	info, err := os.Stat(token.Path)
	if err != nil {
		if os.IsNotExist(err) {
			token.Status = model.StatusCompromised
			return model.CheckResult{
				Token:   token,
				Action:  model.ActionDeleted,
				Changed: previousStatus != model.StatusCompromised,
			}
		}

		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("stat file token %d: %w", token.ID, err)}
	}

	content, err := os.ReadFile(token.Path)
	if err != nil {
		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("read file token %d: %w", token.ID, err)}
	}

	currentHash := hashBytes(content)
	currentMTime := info.ModTime().UTC()

	changed := currentHash != token.ContentHash
	if !changed && previousMTime != nil && !currentMTime.Equal(*previousMTime) {
		changed = true
	}

	token.ContentHash = currentHash
	token.LastKnownMTime = &currentMTime
	if changed {
		token.Status = model.StatusCompromised
		return model.CheckResult{Token: token, Action: model.ActionModified, Changed: true}
	}

	token.Status = preserveStatus(previousStatus)
	return model.CheckResult{Token: token}
}

func (m *Manager) checkRegistry(token model.Honeytoken) model.CheckResult {
	now := time.Now().UTC()
	token.LastCheckAt = &now
	token.UpdatedAt = now
	previousStatus := token.Status
	previousMTime := token.LastKnownMTime

	info, err := os.Stat(token.Path)
	if err != nil {
		if os.IsNotExist(err) {
			token.Status = model.StatusCompromised
			return model.CheckResult{
				Token:   token,
				Action:  model.ActionDeleted,
				Changed: previousStatus != model.StatusCompromised,
			}
		}

		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("stat registry token %d: %w", token.ID, err)}
	}

	content, err := os.ReadFile(token.Path)
	if err != nil {
		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("read registry token %d: %w", token.ID, err)}
	}

	currentHash := hashBytes(content)
	currentMTime := info.ModTime().UTC()
	changed := token.ContentHash != "" && currentHash != token.ContentHash

	if previousMTime != nil && !currentMTime.Equal(*previousMTime) {
		changed = true
	}

	token.ContentHash = currentHash
	token.LastKnownMTime = &currentMTime

	if changed {
		token.Status = model.StatusCompromised
		return model.CheckResult{Token: token, Action: model.ActionModified, Changed: true}
	}

	token.Status = preserveStatus(previousStatus)
	return model.CheckResult{Token: token}
}

func (m *Manager) checkBrowserCredential(token model.Honeytoken) model.CheckResult {
	now := time.Now().UTC()
	token.LastCheckAt = &now
	token.UpdatedAt = now
	previousStatus := token.Status

	info, err := os.Stat(token.Path)
	if err != nil {
		if os.IsNotExist(err) {
			token.Status = model.StatusCompromised
			return model.CheckResult{
				Token:   token,
				Action:  model.ActionDeleted,
				Changed: previousStatus != model.StatusCompromised,
			}
		}

		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("stat browser token %d: %w", token.ID, err)}
	}

	atime, err := readAccessTime(info)
	if err != nil {
		token.Status = model.StatusError
		return model.CheckResult{Token: token, Err: fmt.Errorf("read browser token atime %d: %w", token.ID, err)}
	}

	changed := false
	if token.LastKnownATime != nil && atime.After(*token.LastKnownATime) {
		changed = true
	}

	token.LastKnownATime = atime
	if changed {
		token.Status = model.StatusCompromised
		return model.CheckResult{Token: token, Action: model.ActionRead, Changed: true}
	}

	token.Status = preserveStatus(previousStatus)
	return model.CheckResult{Token: token}
}

func hashString(value string) string {
	return hashBytes([]byte(value))
}

func hashBytes(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

func sanitizeFileName(value string) string {
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_", "@", "_")
	return replacer.Replace(value)
}

func preserveStatus(previous string) string {
	if previous == model.StatusCompromised {
		return model.StatusCompromised
	}

	return model.StatusArmed
}
