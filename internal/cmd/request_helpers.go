package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dedene/frontapp-cli/internal/api"
)

func loadBody(body, bodyFile string) (string, error) {
	if strings.TrimSpace(bodyFile) == "" {
		return body, nil
	}

	data, err := os.ReadFile(bodyFile)
	if err != nil {
		return "", fmt.Errorf("read body file: %w", err)
	}

	return string(data), nil
}

func attachmentFiles(paths []string) []api.MultipartFile {
	files := make([]api.MultipartFile, 0, len(paths))
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}

		files = append(files, api.MultipartFile{
			FieldName: "attachments[]",
			Path:      path,
		})
	}

	return files
}

func postWithAttachments(
	ctx context.Context,
	client *api.Client,
	path string,
	fields map[string]any,
	attachments []string,
	out interface{},
) error {
	files := attachmentFiles(attachments)
	if len(files) == 0 {
		return client.Post(ctx, path, fields, out)
	}

	return client.PostMultipart(ctx, path, fields, files, out)
}

func patchWithAttachments(
	ctx context.Context,
	client *api.Client,
	path string,
	fields map[string]any,
	attachments []string,
	out interface{},
) error {
	files := attachmentFiles(attachments)
	if len(files) == 0 {
		return client.Patch(ctx, path, fields, out)
	}

	return client.PatchMultipart(ctx, path, fields, files, out)
}
