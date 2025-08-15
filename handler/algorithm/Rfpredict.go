// handler/algorithm/RfPredict.go
package algorithm

import (
	"github.com/bgmp/handler"
	"github.com/bgmp/service"
	"github.com/gin-gonic/gin"
    "github.com/bgmp/config"
	"github.com/bgmp/middleware"
	"github.com/bgmp/model"
	"github.com/bgmp/service"
)

func (b Base) RfPredict(c *gin.Context, req *RfPredictRequest) *RfPredictResponse {
	result, err := service.RfPredict(req)
	if err != nil {
		handler.Errorf(c, err.Error())
		return nil
	}
	return &RfPredictResponse{
		Status:     "success",
		Prediction: result.Prediction,
	}
}

type RfPredictRequest struct {
	HypoglycemicAgents int     `json:"hypoglycemic_agents"`
	FastingCPeptide    float64 `json:"fasting_c_peptide"`
	Hba1c              float64 `json:"hba1c"`
	GlycatedAlbumin    float64 `json:"glycated_albumin"`
	Hypoglycemia       int     `json:"hypoglycemia"`
}

type RfPredictResponse struct {
	Status     string  `json:"status"`
	Prediction float64 `json:"prediction"`
}