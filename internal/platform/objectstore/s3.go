package objectstore

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"kam/internal/platform/awssign"
	"kam/internal/platform/config"
)

type S3 struct {
	endpoint                           url.URL
	bucket, region, key, secret, token string
	virtualHost                        bool
	client                             http.Client
}

var bucketName = regexp.MustCompile("^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$")

// New returns nil when attachments are disabled.
func New(c config.Storage) (*S3, error) {
	if c.Endpoint == "" && c.Bucket == "" && c.AccessKey == "" && c.SecretKey == "" && c.SessionToken == "" {
		return nil, nil
	}
	return open(c, words{
		endpoint:   "KAM_S3_ENDPOINT must be an HTTP or HTTPS service URL without a path, credentials, query or fragment",
		required:   "set KAM_S3_BUCKET, KAM_S3_ACCESS_KEY and KAM_S3_SECRET_KEY",
		addressing: "KAM_S3_ADDRESSING must be path or virtual",
	})
}

// Open is New for storage that someone typed into the settings, so its errors name the fields of the form.
func Open(c config.Storage) (*S3, error) {
	return open(c, words{
		endpoint:   "The endpoint must be an HTTP or HTTPS address without a path, user, query or fragment, such as https://s3.eu-central-1.amazonaws.com.",
		required:   "Fill in a bucket name of 3 to 63 lowercase letters, digits, dots or dashes, an access key and a secret key.",
		addressing: "Addressing must be path or virtual.",
	})
}

type words struct{ endpoint, required, addressing string }

func open(c config.Storage, say words) (*S3, error) {
	endpoint, bucket, key, secret, token := c.Endpoint, c.Bucket, c.AccessKey, c.SecretKey, c.SessionToken
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return nil, errors.New(say.endpoint)
	}
	if !bucketName.MatchString(bucket) || strings.Contains(bucket, "..") || key == "" || secret == "" {
		return nil, errors.New(say.required)
	}
	style := c.Addressing
	if style != "" && style != "path" && style != "virtual" {
		return nil, errors.New(say.addressing)
	}
	if style == "virtual" && net.ParseIP(parsed.Hostname()) != nil {
		return nil, errors.New("virtual S3 addressing requires a DNS endpoint")
	}
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	return &S3{
		endpoint: *parsed, bucket: bucket, region: region, key: key, secret: secret, token: token, virtualHost: style == "virtual",
		client: http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

// Where names the storage for people: its host and bucket, never its keys.
func (s *S3) Where() string { return s.endpoint.Host + "/" + s.bucket }

// ErrMissing means that the storage answered and does not have the file.
var ErrMissing = errors.New("S3 does not have this file")

const emptyPayloadHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func (s *S3) Put(ctx context.Context, key string, payload io.Reader, size int64, hash string) (*http.Response, error) {
	return s.request(ctx, http.MethodPut, key, nil, payload, size, hash, "")
}

func (s *S3) Get(ctx context.Context, key string) (*http.Response, error) {
	return s.request(ctx, http.MethodGet, key, nil, http.NoBody, 0, emptyPayloadHash, "")
}

func (s *S3) GetRange(ctx context.Context, key string, start, end int64) (*http.Response, error) {
	return s.request(ctx, http.MethodGet, key, nil, http.NoBody, 0, emptyPayloadHash, fmt.Sprintf("bytes=%d-%d", start, end))
}

func (s *S3) Delete(ctx context.Context, key string) (*http.Response, error) {
	return s.request(ctx, http.MethodDelete, key, nil, http.NoBody, 0, emptyPayloadHash, "")
}

// Object is one file that List found.
type Object struct {
	Key          string    `xml:"Key"`
	Size         int64     `xml:"Size"`
	ETag         string    `xml:"ETag"`
	LastModified time.Time `xml:"LastModified"`
}

// List returns every file whose key starts with prefix, a thousand at a time from the storage.
func (s *S3) List(ctx context.Context, prefix string) ([]Object, error) {
	var all []Object
	token := ""
	for {
		query := url.Values{"list-type": {"2"}, "prefix": {prefix}}
		if token != "" {
			query.Set("continuation-token", token)
		}
		resp, err := s.request(ctx, http.MethodGet, "", query, http.NoBody, 0, emptyPayloadHash, "")
		if err != nil {
			return nil, err
		}
		var page struct {
			Contents  []Object `xml:"Contents"`
			Truncated bool     `xml:"IsTruncated"`
			Next      string   `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("the list of files from S3 could not be read: %w", err)
		}
		all = append(all, page.Contents...)
		if !page.Truncated || page.Next == "" {
			return all, nil
		}
		token = page.Next
	}
}

func (s *S3) request(ctx context.Context, method, key string, query url.Values, payload io.Reader, size int64, payloadHash, byteRange string) (*http.Response, error) {
	if size == 0 {
		payload = http.NoBody
	}
	target := s.endpoint
	target.Path = "/" + s.bucket + "/" + key
	if s.virtualHost {
		target.Host = s.bucket + "." + target.Host
		target.Path = "/" + key
	}
	if query != nil {
		target.RawQuery = query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), payload)
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}
	s.sign(req, payloadHash, time.Now().UTC())
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// A wrong bucket is also "not found", but says nothing about the file.
		said, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound && bytes.Contains(said, []byte("<Code>NoSuchKey</Code>")) {
			return nil, ErrMissing
		}
		return nil, refused(method, resp.StatusCode, said)
	}
	return resp, nil
}

// refused says in plain words why the storage said no, from the code in its answer.
func refused(method string, status int, said []byte) error {
	var answer struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
		Region  string `xml:"Region"`
	}
	_ = xml.Unmarshal(said, &answer)
	plain := map[string]string{
		"AccessDenied":                       "access denied: the key may not do this in this bucket and folder",
		"AllAccessDisabled":                  "access denied: the key may not do this in this bucket and folder",
		"InvalidAccessKeyId":                 "the storage doesn't know this access key",
		"SignatureDoesNotMatch":              "the secret key doesn't belong to this access key",
		"NoSuchBucket":                       "there is no bucket with this name",
		"PermanentRedirect":                  "the bucket is in another region",
		"AuthorizationHeaderMalformed":       "the bucket is in another region",
		"IllegalLocationConstraintException": "the bucket is in another region",
	}[answer.Code]
	switch {
	case plain != "" && strings.HasSuffix(plain, "another region") && answer.Region != "":
		plain += " (" + answer.Region + ")"
	case plain == "" && status == http.StatusForbidden:
		plain = "access denied: the key may not do this in this bucket and folder"
	case plain == "" && status == http.StatusMovedPermanently:
		plain = "the bucket is in another region"
	case plain == "" && answer.Code != "":
		plain = answer.Code
		if answer.Message != "" {
			plain += ": " + answer.Message
		}
	case plain == "":
		plain = "it answered with an error"
	}
	return fmt.Errorf("S3 %s: %s (HTTP %d)", method, plain, status)
}

func (s *S3) sign(req *http.Request, payloadHash string, now time.Time) {
	awssign.Sign(req, "s3", awssign.Credentials{Region: s.region, Key: s.key, Secret: s.secret, Token: s.token}, payloadHash, now)
}
