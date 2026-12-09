// Real-world example: an S3-compatible object uploader configured with setter methods.
//
// In production, replace the simulated upload with a call to the AWS SDK
// (s3.PutObject) or any S3-compatible API (MinIO, GCS interop layer).
// The configuration object pattern fits here because the uploader is
// often created once at startup and reconfigured per environment via
// environment variables or feature flags.
package main

import (
	"errors"
	"fmt"
	"strings"
)

// S3Uploader uploads files to an S3-compatible object store.
type S3Uploader struct {
	bucket               string
	region               string
	endpoint             string
	acl                  string
	serverSideEncryption string
	partSizeMB           int
}

// NewS3Uploader returns an uploader with safe defaults.
func NewS3Uploader() *S3Uploader {
	return &S3Uploader{
		region:     "us-east-1",
		acl:        "private",
		partSizeMB: 5, // minimum multipart upload part size in AWS S3
	}
}

// SetBucket sets the target bucket.
func (u *S3Uploader) SetBucket(bucket string) {
	u.bucket = bucket
}

// SetRegion sets the AWS region the bucket lives in.
func (u *S3Uploader) SetRegion(region string) {
	u.region = region
}

// SetEndpoint overrides the S3 endpoint (useful for MinIO or localstack).
func (u *S3Uploader) SetEndpoint(endpoint string) {
	u.endpoint = endpoint
}

// SetACL sets the canned ACL for uploaded objects (private, public-read, etc.).
func (u *S3Uploader) SetACL(acl string) {
	u.acl = acl
}

// SetServerSideEncryption enables server-side encryption (AES256 or aws:kms).
func (u *S3Uploader) SetServerSideEncryption(algo string) {
	u.serverSideEncryption = algo
}

// SetPartSizeMB sets the size of each part in a multipart upload.
// Parts smaller than 5 MB are rejected by S3 (except for the last part).
func (u *S3Uploader) SetPartSizeMB(mb int) {
	if mb < 5 {
		mb = 5
	}
	u.partSizeMB = mb
}

// Upload simulates uploading an object to the configured bucket.
func (u *S3Uploader) Upload(key string, content []byte) error {
	if u.bucket == "" {
		return errors.New("s3: bucket must be set before Upload")
	}
	endpoint := u.endpoint
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://s3.%s.amazonaws.com", u.region)
	}
	enc := u.serverSideEncryption
	if enc == "" {
		enc = "none"
	}
	fmt.Printf("PUT %s/%s via %s (acl=%s enc=%s partSize=%dMB, %d bytes)\n",
		u.bucket, key, endpoint, u.acl, enc, u.partSizeMB, len(content))
	return nil
}

func main() {
	// Production uploader: private bucket with encryption.
	prod := NewS3Uploader()
	prod.SetBucket("acme-prod-assets")
	prod.SetRegion("eu-west-1")
	prod.SetServerSideEncryption("AES256")
	prod.SetPartSizeMB(10)
	if err := prod.Upload("images/hero.jpg", []byte(strings.Repeat("x", 2048))); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println()

	// Local development uploader: points at a localstack container.
	dev := NewS3Uploader()
	dev.SetBucket("local-test-bucket")
	dev.SetEndpoint("http://localhost:4566")
	if err := dev.Upload("test/sample.txt", []byte("hello localstack")); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println()

	// Public CDN bucket: objects are readable by anyone.
	cdn := NewS3Uploader()
	cdn.SetBucket("acme-cdn-public")
	cdn.SetRegion("us-east-1")
	cdn.SetACL("public-read")
	if err := cdn.Upload("static/app.js", []byte(strings.Repeat("j", 512))); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println()

	// Validation: missing bucket.
	noBucket := NewS3Uploader()
	if err := noBucket.Upload("file.txt", []byte("data")); err != nil {
		fmt.Println("missing bucket:", err)
	}
}
