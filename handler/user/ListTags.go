package user

import (
	"github.com/bgmp/model"
	"github.com/gin-gonic/gin"
)

func (b Base) ListTags(c *gin.Context, req *DeleteBgRequest) *ListTagsResponse {
	return &ListTagsResponse{
		Tags: model.Tags,
	}
}

type ListTagsRequest struct {
}

type ListTagsResponse struct {
	Tags []string `json:"tags"`
}
