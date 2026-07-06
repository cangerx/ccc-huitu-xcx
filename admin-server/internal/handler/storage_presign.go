package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"ai-xcx-admin/internal/config"
)

const (
	amzAlgorithm       = "AWS4-HMAC-SHA256"
	amzUnsignedPayload = "UNSIGNED-PAYLOAD"
)

type presignedUpload struct {
	UploadURL string
	PublicURL string
	Headers   map[string]string
	Expires   int
}

func presignObjectUpload(storage config.StorageConfig, objectKey, contentType string, now time.Time) (presignedUpload, error) {
	driver := config.NormalizeStorageDriver(storage.Driver)
	if !config.IsObjectStorageDriver(driver) {
		return presignedUpload{}, errors.New("当前存储驱动不支持直传")
	}
	endpoint, err := normalizeStorageEndpoint(storage.Endpoint)
	if err != nil {
		return presignedUpload{}, err
	}
	bucket := strings.TrimSpace(storage.Bucket)
	region := strings.TrimSpace(storage.Region)
	accessKey := strings.TrimSpace(storage.AccessKey)
	secretKey := strings.TrimSpace(storage.SecretKey)
	if bucket == "" || region == "" || accessKey == "" || secretKey == "" {
		return presignedUpload{}, errors.New("对象存储配置不完整")
	}

	contentType = strings.TrimSpace(strings.Split(contentType, ";")[0])
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	objectKey = cleanObjectKey(objectKey)
	expires := storage.PresignExpiresSeconds
	if expires <= 0 {
		expires = config.DefaultStoragePresignExpiresSeconds
	}

	signedURL := objectURL(endpoint, bucket, objectKey, storage.ForcePathStyle)
	query := signedURL.Query()
	amzTime := now.UTC().Format("20060102T150405Z")
	dateStamp := now.UTC().Format("20060102")
	credentialScope := dateStamp + "/" + region + "/s3/aws4_request"
	query.Set("X-Amz-Algorithm", amzAlgorithm)
	query.Set("X-Amz-Credential", accessKey+"/"+credentialScope)
	query.Set("X-Amz-Date", amzTime)
	query.Set("X-Amz-Expires", strconv.Itoa(expires))
	query.Set("X-Amz-SignedHeaders", "content-type;host;x-amz-content-sha256")
	signedURL.RawQuery = canonicalQueryString(query)

	canonicalHeaders := "content-type:" + contentType + "\n" +
		"host:" + signedURL.Host + "\n" +
		"x-amz-content-sha256:" + amzUnsignedPayload + "\n"
	canonicalRequest := strings.Join([]string{
		"PUT",
		canonicalURI(signedURL.EscapedPath()),
		signedURL.RawQuery,
		canonicalHeaders,
		"content-type;host;x-amz-content-sha256",
		amzUnsignedPayload,
	}, "\n")
	stringToSign := strings.Join([]string{
		amzAlgorithm,
		amzTime,
		credentialScope,
		hexSHA256(canonicalRequest),
	}, "\n")
	signingKey := s3SigningKey(secretKey, dateStamp, region)
	signature := hexHMACSHA256(signingKey, stringToSign)

	query.Set("X-Amz-Signature", signature)
	signedURL.RawQuery = canonicalQueryString(query)

	return presignedUpload{
		UploadURL: signedURL.String(),
		PublicURL: publicObjectURL(storage.PublicURL, objectKey),
		Expires:   expires,
		Headers: map[string]string{
			"Content-Type":         contentType,
			"x-amz-content-sha256": amzUnsignedPayload,
		},
	}, nil
}

func normalizeStorageEndpoint(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("对象存储endpoint不能为空")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("对象存储endpoint格式错误")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed, nil
}

func objectURL(endpoint *url.URL, bucket, objectKey string, forcePathStyle bool) url.URL {
	out := *endpoint
	if forcePathStyle {
		out.Path = joinURLPath(out.Path, bucket, objectKey)
		return out
	}
	out.Host = bucket + "." + out.Host
	out.Path = joinURLPath(out.Path, objectKey)
	return out
}

func publicObjectURL(publicURL, objectKey string) string {
	publicURL = strings.TrimSpace(publicURL)
	if publicURL == "" {
		return ""
	}
	return strings.TrimRight(publicURL, "/") + "/" + cleanObjectKey(objectKey)
}

func cleanObjectKey(objectKey string) string {
	objectKey = strings.TrimSpace(strings.ReplaceAll(objectKey, "\\", "/"))
	objectKey = strings.TrimPrefix(path.Clean("/"+objectKey), "/")
	if objectKey == "." || objectKey == "" {
		return "uploads/file"
	}
	return objectKey
}

func joinURLPath(parts ...string) string {
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Trim(part, "/")
		if part != "" {
			cleaned = append(cleaned, part)
		}
	}
	if len(cleaned) == 0 {
		return "/"
	}
	return "/" + strings.Join(cleaned, "/")
}

func canonicalURI(escapedPath string) string {
	if escapedPath == "" {
		return "/"
	}
	return escapedPath
}

func canonicalQueryString(values url.Values) string {
	type pair struct {
		key   string
		value string
	}
	pairs := make([]pair, 0)
	for key, vals := range values {
		encodedKey := awsQueryEscape(key)
		if len(vals) == 0 {
			pairs = append(pairs, pair{key: encodedKey})
			continue
		}
		for _, value := range vals {
			pairs = append(pairs, pair{key: encodedKey, value: awsQueryEscape(value)})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].key == pairs[j].key {
			return pairs[i].value < pairs[j].value
		}
		return pairs[i].key < pairs[j].key
	})
	encoded := make([]string, 0, len(pairs))
	for _, p := range pairs {
		encoded = append(encoded, p.key+"="+p.value)
	}
	return strings.Join(encoded, "&")
}

func awsQueryEscape(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}

func hexSHA256(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func hexHMACSHA256(key []byte, value string) string {
	sum := hmacSHA256(key, value)
	return hex.EncodeToString(sum)
}

func hmacSHA256(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}

func s3SigningKey(secret, dateStamp, region string) []byte {
	dateKey := hmacSHA256([]byte("AWS4"+secret), dateStamp)
	regionKey := hmacSHA256(dateKey, region)
	serviceKey := hmacSHA256(regionKey, "s3")
	return hmacSHA256(serviceKey, "aws4_request")
}
