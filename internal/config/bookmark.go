package config

import (
	"github.com/maycon-jesus/mj-cli/pkg/config"
)

type BookmarkConfigInterface interface {
	AddBookmark(name, path string)
	RemoveBookmark(name string)
	GetBookmark(name string) (string, bool)
	GetAllBookmarks() map[string]string
	Save() error
}

type bookmarkConfigDto struct {
	Bookmarks map[string]string `json:"bookmarks"`
}

type bookmarkConfigWrapper struct {
	cfg *config.JSONConfig[bookmarkConfigDto]
}

func NewBookmarkConfig() (BookmarkConfigInterface, error) {
	config, err := config.NewJSONConfig(getJsonConfigPath("bookmark"), defaultBookmarkConfig())
	if err != nil {
		return nil, err
	}

	err = config.Load()
	if err != nil {
		return nil, err
	}

	return &bookmarkConfigWrapper{cfg: config}, nil
}

func defaultBookmarkConfig() bookmarkConfigDto {
	return bookmarkConfigDto{
		Bookmarks: make(map[string]string),
	}
}

func (w *bookmarkConfigWrapper) Save() error {
	return w.cfg.Save()
}

func (w *bookmarkConfigWrapper) AddBookmark(name, path string) {
	w.cfg.Config.Bookmarks[name] = path
}

func (w *bookmarkConfigWrapper) RemoveBookmark(name string) {
	delete(w.cfg.Config.Bookmarks, name)
}

func (w *bookmarkConfigWrapper) GetBookmark(name string) (string, bool) {
	url, exists := w.cfg.Config.Bookmarks[name]
	return url, exists
}

func (w *bookmarkConfigWrapper) GetAllBookmarks() map[string]string {
	return w.cfg.Config.Bookmarks
}
