package localstream

import (
	"net/http"
	"net/url"
	"strconv"
)

type SubtitleInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	LangShort string `json:"lang_short"`
	Lang      string `json:"lang"`
}

type SubtitleProviderResult struct {
	Name      string `json:"name"`
	Name2     string `json:"name2"`
	Lang      string `json:"lang"`
	LangShort string `json:"lang_short"`
	Author    string `json:"author"`
	Url       string `json:"url"`
}

type SubtitleSupportedLanguage struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

func (c *Localstream) SubtitleLanguages() ([]SubtitleSupportedLanguage, error) {
	var result []SubtitleSupportedLanguage
	err := c.request(http.MethodGet, "/api/v1/subtitles/languages", nil, &result)
	return result, err
}

func (c *Localstream) MovieSubtitles(movieID string) ([]SubtitleInfo, error) {
	var result []SubtitleInfo
	err := c.request(http.MethodGet, "/api/v1/movie/subtitles/"+url.PathEscape(movieID), nil, &result)
	return result, err
}

func (c *Localstream) SearchMovieSubtitles(query, lang string) ([]SubtitleProviderResult, error) {
	var result []SubtitleProviderResult
	params := url.Values{"q": {query}, "lang": {lang}}
	err := c.request(http.MethodPost, "/api/v1/movie/subtitles/search?"+params.Encode(), nil, &result)
	return result, err
}

func (c *Localstream) CreateMovieSubtitle(movieID string, request SubtitleProviderResult) error {
	return c.request(http.MethodPost, "/api/v1/movie/subtitles/"+url.PathEscape(movieID)+"/create", request, nil)
}

func (c *Localstream) EpisodeSubtitles(episodeID string) ([]SubtitleInfo, error) {
	var result []SubtitleInfo
	err := c.request(http.MethodGet, "/api/v1/show/subtitles/"+url.PathEscape(episodeID), nil, &result)
	return result, err
}

func (c *Localstream) SearchEpisodeSubtitles(show string, season, episode int, lang string) ([]SubtitleProviderResult, error) {
	var result []SubtitleProviderResult
	params := url.Values{
		"show":    {show},
		"season":  {strconv.Itoa(season)},
		"episode": {strconv.Itoa(episode)},
		"lang":    {lang},
	}
	err := c.request(http.MethodPost, "/api/v1/show/subtitles/search?"+params.Encode(), nil, &result)
	return result, err
}

func (c *Localstream) CreateEpisodeSubtitle(episodeID string, request SubtitleProviderResult) error {
	return c.request(http.MethodPost, "/api/v1/show/subtitles/"+url.PathEscape(episodeID)+"/create", request, nil)
}
