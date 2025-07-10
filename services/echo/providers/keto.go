package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

type KetoClient struct {
	readURL  string
	writeURL string
	logger   *zap.Logger
	client   *http.Client
}

func NewKetoClient(lc fx.Lifecycle, logger *zap.Logger) (*KetoClient, error) {
	ketoReadURL := os.Getenv("KETO_READ_URL")
	if ketoReadURL == "" {
		ketoReadURL = "http://keto:4466"
	}

	ketoWriteURL := os.Getenv("KETO_WRITE_URL")
	if ketoWriteURL == "" {
		ketoWriteURL = "http://keto:4467"
	}

	client := &KetoClient{
		readURL:  ketoReadURL,
		writeURL: ketoWriteURL,
		logger:   logger,
		client:   &http.Client{},
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Keto client initialized",
				zap.String("read_url", ketoReadURL),
				zap.String("write_url", ketoWriteURL))
			return nil
		},
	})

	return client, nil
}

func (k *KetoClient) CheckPermission(ctx context.Context, namespace, object, relation, subjectID string) (bool, error) {
	url := fmt.Sprintf("%s/relation-tuples/check", k.readURL)
	
	body := fmt.Sprintf(`{
		"namespace": "%s",
		"object": "%s",
		"relation": "%s",
		"subject_id": "%s"
	}`, namespace, object, relation, subjectID)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBufferString(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := k.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
		return false, nil
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result struct {
		Allowed bool `json:"allowed"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}

	return result.Allowed, nil
}

func (k *KetoClient) AddPermission(ctx context.Context, namespace, object, relation, subjectID string) error {
	url := fmt.Sprintf("%s/admin/relation-tuples", k.writeURL)
	
	body := fmt.Sprintf(`{
		"namespace": "%s",
		"object": "%s",
		"relation": "%s",
		"subject_id": "%s"
	}`, namespace, object, relation, subjectID)

	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewBufferString(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := k.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to add permission: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	k.logger.Info("Permission added",
		zap.String("namespace", namespace),
		zap.String("object", object),
		zap.String("relation", relation),
		zap.String("subject", subjectID))

	return nil
}

func (k *KetoClient) RemovePermission(ctx context.Context, namespace, object, relation, subjectID string) error {
	url := fmt.Sprintf("%s/admin/relation-tuples?namespace=%s&object=%s&relation=%s&subject_id=%s",
		k.writeURL, namespace, object, relation, subjectID)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	resp, err := k.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to remove permission: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	k.logger.Info("Permission removed",
		zap.String("namespace", namespace),
		zap.String("object", object),
		zap.String("relation", relation),
		zap.String("subject", subjectID))

	return nil
}