package s3client

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	BucketName  = "chat-attachments"
	MaxFileSize = 10 * 1024 * 1024 // 10MB
)

type S3Client struct {
	client *s3.Client
	bucket string
}

// NewS3Client creates a new S3 client configured for LocalStack
func NewS3Client(endpoint string) (*S3Client, error) {
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if endpoint != "" {
			return aws.Endpoint{
				URL:               endpoint,
				HostnameImmutable: true,
				Source:            aws.EndpointSourceCustom,
			}, nil
		}
		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("us-east-1"),
		config.WithEndpointResolverWithOptions(customResolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %w", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	s3Client := &S3Client{
		client: client,
		bucket: BucketName,
	}

	// Create bucket if it doesn't exist
	if err := s3Client.createBucketIfNotExists(); err != nil {
		log.Printf("Warning: Could not create S3 bucket: %v", err)
	}

	return s3Client, nil
}

// createBucketIfNotExists creates the bucket if it doesn't already exist
func (s *S3Client) createBucketIfNotExists() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.bucket),
	})

	if err == nil {
		log.Println("S3 bucket already exists:", s.bucket)
		return nil
	}

	// Bucket doesn't exist, create it
	_, err = s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(s.bucket),
	})

	if err != nil {
		return fmt.Errorf("failed to create bucket: %w", err)
	}

	log.Println("S3 bucket created:", s.bucket)
	return nil
}

// UploadFile uploads a file to S3 and returns the file URL
func (s *S3Client) UploadFile(fileName string, fileData []byte, contentType string) (string, error) {
	if len(fileData) > MaxFileSize {
		return "", fmt.Errorf("file size exceeds maximum allowed size of 10MB")
	}

	// Generate unique filename with timestamp
	timestamp := time.Now().Unix()
	key := fmt.Sprintf("%d_%s", timestamp, fileName)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(fileData),
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Return the S3 URL
	fileURL := fmt.Sprintf("http://localhost:4566/%s/%s", s.bucket, key)
	log.Printf("File uploaded successfully: %s", fileURL)
	return fileURL, nil
}

// GetFileURL returns the URL for a file stored in S3
func (s *S3Client) GetFileURL(key string) string {
	return fmt.Sprintf("http://localhost:4566/%s/%s", s.bucket, key)
}
