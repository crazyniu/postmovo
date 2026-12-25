package mediastore

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

func TestS3CopyStaysInsideTheStorage(t *testing.T) {
	var method, path, source string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, source = r.Method, r.URL.Path, r.Header.Get("X-Amz-Copy-Source")
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<CopyObjectResult><ETag>"1"</ETag></CopyObjectResult>`)
	}))
	defer server.Close()
	client := s3.NewFromConfig(aws.Config{
		Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: s3HTTPClient(),
	}, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(server.URL)
		options.UsePathStyle = true
	})
	storage := newS3StorageWithClients(client, nil, S3Config{Bucket: "media"})

	require.NoError(t, storage.Copy(t.Context(), "incoming-a b.mp4", "a-1.mp4"))
	require.Equal(t, http.MethodPut, method)
	require.Equal(t, "/media/a-1.mp4", path)
	require.Equal(t, "media/incoming-a%20b.mp4", source)
}
