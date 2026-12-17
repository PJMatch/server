package services

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/PJMatch/server/internal/models"
	"github.com/PJMatch/server/internal/repositories"
)

var (
	ErrSignNotFound  = errors.New("sign not found")
	ErrVideoNotFound = errors.New("video not found")
)

type SignService interface {
	List(ctx context.Context, category, search string) ([]models.Sign, error)
	// VideoPath returns the path of the sign's reference video file.
	// ErrSignNotFound: no such sign; ErrVideoNotFound: the sign has no video.
	VideoPath(ctx context.Context, slug string) (string, error)
	// VideoURL returns the path of the sign's video endpoint, relative to the
	// API base (e.g. "/signs/pieniadze/video"), or "" when it has no video.
	VideoURL(sign models.Sign) string
}

type signService struct {
	repo      repositories.SignRepository
	videosDir string
}

// videosDir holds the reference videos, named <sign number>.mp4
func NewSignService(repo repositories.SignRepository, videosDir string) SignService {
	return &signService{repo: repo, videosDir: videosDir}
}

func (s *signService) List(ctx context.Context, category, search string) ([]models.Sign, error) {
	return s.repo.List(ctx, category, search)
}

func (s *signService) VideoPath(ctx context.Context, slug string) (string, error) {
	sign, err := s.repo.FindBySlug(ctx, slug)
	if errors.Is(err, repositories.ErrSignNotFound) {
		return "", ErrSignNotFound
	}
	if err != nil {
		return "", err
	}
	path, ok := s.videoFile(*sign)
	if !ok {
		return "", ErrVideoNotFound
	}
	return path, nil
}

func (s *signService) VideoURL(sign models.Sign) string {
	if _, ok := s.videoFile(sign); !ok {
		return ""
	}
	return "/signs/" + url.PathEscape(sign.Slug) + "/video"
}

// videoFile returns the path of the sign's video and whether that file exists.
// The file name is built from the number, never from user input, so a request
// can't reach files outside videosDir.
func (s *signService) videoFile(sign models.Sign) (string, bool) {
	if sign.Number == nil {
		return "", false
	}
	path := filepath.Join(s.videosDir, strconv.Itoa(*sign.Number)+".mp4")
	info, err := os.Stat(path)
	return path, err == nil && info.Mode().IsRegular()
}
