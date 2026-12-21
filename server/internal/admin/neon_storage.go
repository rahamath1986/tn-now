package admin

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultNeonAdBucket = "ad-uploads"

var neonS3HTTPClient = &http.Client{Timeout: 20 * time.Second}

type neonS3Config struct {
	Endpoint      string
	AccessKeyID   string
	SecretKey     string
	Region        string
	Bucket        string
	PublicBaseURL string
}

func loadNeonS3ConfigFromEnv() (neonS3Config, bool) {
	endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv("AWS_ENDPOINT_URL_S3")), "/")
	accessKey := strings.TrimSpace(os.Getenv("AWS_ACCESS_KEY_ID"))
	secretKey := strings.TrimSpace(os.Getenv("AWS_SECRET_ACCESS_KEY"))
	if endpoint == "" || accessKey == "" || secretKey == "" {
		return neonS3Config{}, false
	}

	region := strings.TrimSpace(os.Getenv("AWS_REGION"))
	if region == "" {
		region = "ap-southeast-1"
	}
	bucket := strings.TrimSpace(os.Getenv("NEON_AD_BUCKET"))
	if bucket == "" {
		bucket = defaultNeonAdBucket
	}
	publicBase := strings.TrimRight(strings.TrimSpace(os.Getenv("NEON_AD_PUBLIC_BASE_URL")), "/")

	return neonS3Config{
		Endpoint:      endpoint,
		AccessKeyID:   accessKey,
		SecretKey:     secretKey,
		Region:        region,
		Bucket:        bucket,
		PublicBaseURL: publicBase,
	}, true
}

// uploadToNeonObjectStorage uploads an object using path-style S3 addressing and AWS SigV4.
// Returns the public URL for the uploaded object.
func uploadToNeonObjectStorage(
	ctx context.Context,
	cfg neonS3Config,
	objectKey string,
	data []byte,
	contentType string,
	httpClient *http.Client,
) (string, error) {
	objectKey = strings.TrimLeft(objectKey, "/")
	if objectKey == "" {
		return "", fmt.Errorf("object key is required")
	}

	parsedEndpoint, err := url.Parse(cfg.Endpoint)
	if err != nil || parsedEndpoint.Host == "" {
		return "", fmt.Errorf("invalid AWS_ENDPOINT_URL_S3")
	}

	basePath := strings.TrimRight(parsedEndpoint.Path, "/")
	canonicalURI := basePath + "/" + awsURIEncodePath(cfg.Bucket+"/"+objectKey)
	requestURL := parsedEndpoint.Scheme + "://" + parsedEndpoint.Host + canonicalURI

	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	payloadHash := sha256Hex(data)
	cacheControl := "public, max-age=31536000, immutable"

	canonicalHeaders := fmt.Sprintf(
		"cache-control:%s\ncontent-type:%s\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n",
		cacheControl, contentType, parsedEndpoint.Host, payloadHash, amzDate,
	)
	signedHeaders := "cache-control;content-type;host;x-amz-content-sha256;x-amz-date"

	canonicalRequest := strings.Join([]string{
		http.MethodPut,
		canonicalURI,
		"",
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, cfg.Region)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := awsV4SigningKey(cfg.SecretKey, dateStamp, cfg.Region, "s3")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))
	authHeader := fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		cfg.AccessKeyID, credentialScope, signedHeaders, signature,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, requestURL, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("create S3 request: %w", err)
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", cacheControl)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("Authorization", authHeader)

	client := httpClient
	if client == nil {
		client = neonS3HTTPClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload to Neon Object Storage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("Neon Object Storage PUT failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}

	if cfg.PublicBaseURL != "" {
		return cfg.PublicBaseURL + "/" + awsURIEncodePath(objectKey), nil
	}
	return requestURL, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func awsV4SigningKey(secretKey, dateStamp, region, service string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	return hmacSHA256(kService, "aws4_request")
}

// awsURIEncodePath encodes each path segment per AWS SigV4 (RFC 3986 unreserved chars),
// preserving '/' separators.
func awsURIEncodePath(p string) string {
	segments := strings.Split(p, "/")
	for i, seg := range segments {
		segments[i] = awsURIEncodeSegment(seg)
	}
	return strings.Join(segments, "/")
}

func awsURIEncodeSegment(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
