package main

import (
"strings"
"testing"
)

func TestReviewValidation(t *testing.T) {
tests := []struct {
name    string
request ReviewRequest
wantErr bool
}{
{
name: "valid review",
request: ReviewRequest{
Rating:  5,
Comment: "Very good service",
},
},
{
name: "valid rating without comment",
request: ReviewRequest{
Rating: 3,
},
},
{
name: "rating below minimum",
request: ReviewRequest{
Rating: 0,
},
wantErr: true,
},
{
name: "rating above maximum",
request: ReviewRequest{
Rating: 6,
},
wantErr: true,
},
{
name: "comment too long",
request: ReviewRequest{
Rating:  4,
Comment: strings.Repeat("a", 2001),
},
wantErr: true,
},
{
name: "maximum comment length",
request: ReviewRequest{
Rating:  4,
Comment: strings.Repeat("a", 2000),
},
},
{
name: "trim comment whitespace",
request: ReviewRequest{
Rating:  4,
Comment: "  Helpful doctor  ",
},
},
}

for _, tt := range tests {
t.Run(tt.name, func(t *testing.T) {
err := validateReviewRequest(&tt.request)

if (err != nil) != tt.wantErr {
t.Fatalf("validateReviewRequest() error = %v, wantErr = %v", err, tt.wantErr)
}
})
}
}
