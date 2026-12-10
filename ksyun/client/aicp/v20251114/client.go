package v20251114

import (
	"context"
	"fmt"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common"
	ksyunhttp "github.com/kingsoftcloud/sdk-go/v2/ksyun/common/http"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common/profile"
)

const APIVersion = "2025-11-14"

type Client struct {
	common.Client
}

func NewClient(credential common.Credentials, region string, clientProfile *profile.ClientProfile) (client *Client, err error) {
	client = &Client{}
	client.Init(region).
		WithCredential(credential).
		WithProfile(clientProfile)
	return
}

func NewDescribeKnowledgeBaseModelsRequest() (request *DescribeKnowledgeBaseModelsRequest) {
	request = &DescribeKnowledgeBaseModelsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBaseModels")
	return
}

func NewDescribeKnowledgeBaseModelsResponse() (response *DescribeKnowledgeBaseModelsResponse) {
	response = &DescribeKnowledgeBaseModelsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeKnowledgeBaseModels(request *DescribeKnowledgeBaseModelsRequest) string {
	return c.DescribeKnowledgeBaseModelsWithContext(context.Background(), request)
}

func (c *Client) DescribeKnowledgeBaseModelsSend(request *DescribeKnowledgeBaseModelsRequest) (*DescribeKnowledgeBaseModelsResponse, error) {
	statusCode, msg, err := c.DescribeKnowledgeBaseModelsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeKnowledgeBaseModelsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeKnowledgeBaseModelsWithContext(ctx context.Context, request *DescribeKnowledgeBaseModelsRequest) string {
	if request == nil {
		request = NewDescribeKnowledgeBaseModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBaseModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBaseModelsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeKnowledgeBaseModelsWithContextV2(ctx context.Context, request *DescribeKnowledgeBaseModelsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeKnowledgeBaseModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBaseModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBaseModelsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewActivateKnowledgeBaseServiceRequest() (request *ActivateKnowledgeBaseServiceRequest) {
	request = &ActivateKnowledgeBaseServiceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ActivateKnowledgeBaseService")
	return
}

func NewActivateKnowledgeBaseServiceResponse() (response *ActivateKnowledgeBaseServiceResponse) {
	response = &ActivateKnowledgeBaseServiceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ActivateKnowledgeBaseService(request *ActivateKnowledgeBaseServiceRequest) string {
	return c.ActivateKnowledgeBaseServiceWithContext(context.Background(), request)
}

func (c *Client) ActivateKnowledgeBaseServiceSend(request *ActivateKnowledgeBaseServiceRequest) (*ActivateKnowledgeBaseServiceResponse, error) {
	statusCode, msg, err := c.ActivateKnowledgeBaseServiceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ActivateKnowledgeBaseServiceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ActivateKnowledgeBaseServiceWithContext(ctx context.Context, request *ActivateKnowledgeBaseServiceRequest) string {
	if request == nil {
		request = NewActivateKnowledgeBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateKnowledgeBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateKnowledgeBaseServiceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ActivateKnowledgeBaseServiceWithContextV2(ctx context.Context, request *ActivateKnowledgeBaseServiceRequest) (int, string, error) {
	if request == nil {
		request = NewActivateKnowledgeBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateKnowledgeBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateKnowledgeBaseServiceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRetrieveKnowledgeRequest() (request *RetrieveKnowledgeRequest) {
	request = &RetrieveKnowledgeRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RetrieveKnowledge")
	return
}

func NewRetrieveKnowledgeResponse() (response *RetrieveKnowledgeResponse) {
	response = &RetrieveKnowledgeResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RetrieveKnowledge(request *RetrieveKnowledgeRequest) string {
	return c.RetrieveKnowledgeWithContext(context.Background(), request)
}

func (c *Client) RetrieveKnowledgeSend(request *RetrieveKnowledgeRequest) (*RetrieveKnowledgeResponse, error) {
	statusCode, msg, err := c.RetrieveKnowledgeWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RetrieveKnowledgeResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RetrieveKnowledgeWithContext(ctx context.Context, request *RetrieveKnowledgeRequest) string {
	if request == nil {
		request = NewRetrieveKnowledgeRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RetrieveKnowledge")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRetrieveKnowledgeResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RetrieveKnowledgeWithContextV2(ctx context.Context, request *RetrieveKnowledgeRequest) (int, string, error) {
	if request == nil {
		request = NewRetrieveKnowledgeRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RetrieveKnowledge")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRetrieveKnowledgeResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeChunkRequest() (request *DescribeChunkRequest) {
	request = &DescribeChunkRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeChunk")
	return
}

func NewDescribeChunkResponse() (response *DescribeChunkResponse) {
	response = &DescribeChunkResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeChunk(request *DescribeChunkRequest) string {
	return c.DescribeChunkWithContext(context.Background(), request)
}

func (c *Client) DescribeChunkSend(request *DescribeChunkRequest) (*DescribeChunkResponse, error) {
	statusCode, msg, err := c.DescribeChunkWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeChunkResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeChunkWithContext(ctx context.Context, request *DescribeChunkRequest) string {
	if request == nil {
		request = NewDescribeChunkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeChunk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeChunkResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeChunkWithContextV2(ctx context.Context, request *DescribeChunkRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeChunkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeChunk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeChunkResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewBatchDisplayStatusRequest() (request *BatchDisplayStatusRequest) {
	request = &BatchDisplayStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "BatchDisplayStatus")
	return
}

func NewBatchDisplayStatusResponse() (response *BatchDisplayStatusResponse) {
	response = &BatchDisplayStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) BatchDisplayStatus(request *BatchDisplayStatusRequest) string {
	return c.BatchDisplayStatusWithContext(context.Background(), request)
}

func (c *Client) BatchDisplayStatusSend(request *BatchDisplayStatusRequest) (*BatchDisplayStatusResponse, error) {
	statusCode, msg, err := c.BatchDisplayStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct BatchDisplayStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) BatchDisplayStatusWithContext(ctx context.Context, request *BatchDisplayStatusRequest) string {
	if request == nil {
		request = NewBatchDisplayStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchDisplayStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchDisplayStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) BatchDisplayStatusWithContextV2(ctx context.Context, request *BatchDisplayStatusRequest) (int, string, error) {
	if request == nil {
		request = NewBatchDisplayStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchDisplayStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchDisplayStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDisplayStatusRequest() (request *DisplayStatusRequest) {
	request = &DisplayStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DisplayStatus")
	return
}

func NewDisplayStatusResponse() (response *DisplayStatusResponse) {
	response = &DisplayStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DisplayStatus(request *DisplayStatusRequest) string {
	return c.DisplayStatusWithContext(context.Background(), request)
}

func (c *Client) DisplayStatusSend(request *DisplayStatusRequest) (*DisplayStatusResponse, error) {
	statusCode, msg, err := c.DisplayStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DisplayStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DisplayStatusWithContext(ctx context.Context, request *DisplayStatusRequest) string {
	if request == nil {
		request = NewDisplayStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisplayStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisplayStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DisplayStatusWithContextV2(ctx context.Context, request *DisplayStatusRequest) (int, string, error) {
	if request == nil {
		request = NewDisplayStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisplayStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisplayStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewIndexingStatusRequest() (request *IndexingStatusRequest) {
	request = &IndexingStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "IndexingStatus")
	return
}

func NewIndexingStatusResponse() (response *IndexingStatusResponse) {
	response = &IndexingStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) IndexingStatus(request *IndexingStatusRequest) string {
	return c.IndexingStatusWithContext(context.Background(), request)
}

func (c *Client) IndexingStatusSend(request *IndexingStatusRequest) (*IndexingStatusResponse, error) {
	statusCode, msg, err := c.IndexingStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct IndexingStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) IndexingStatusWithContext(ctx context.Context, request *IndexingStatusRequest) string {
	if request == nil {
		request = NewIndexingStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "IndexingStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewIndexingStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) IndexingStatusWithContextV2(ctx context.Context, request *IndexingStatusRequest) (int, string, error) {
	if request == nil {
		request = NewIndexingStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "IndexingStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewIndexingStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteDocumentRequest() (request *DeleteDocumentRequest) {
	request = &DeleteDocumentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteDocument")
	return
}

func NewDeleteDocumentResponse() (response *DeleteDocumentResponse) {
	response = &DeleteDocumentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteDocument(request *DeleteDocumentRequest) string {
	return c.DeleteDocumentWithContext(context.Background(), request)
}

func (c *Client) DeleteDocumentSend(request *DeleteDocumentRequest) (*DeleteDocumentResponse, error) {
	statusCode, msg, err := c.DeleteDocumentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteDocumentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteDocumentWithContext(ctx context.Context, request *DeleteDocumentRequest) string {
	if request == nil {
		request = NewDeleteDocumentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteDocument")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteDocumentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteDocumentWithContextV2(ctx context.Context, request *DeleteDocumentRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteDocumentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteDocument")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteDocumentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeDocumentRequest() (request *DescribeDocumentRequest) {
	request = &DescribeDocumentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocument")
	return
}

func NewDescribeDocumentResponse() (response *DescribeDocumentResponse) {
	response = &DescribeDocumentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeDocument(request *DescribeDocumentRequest) string {
	return c.DescribeDocumentWithContext(context.Background(), request)
}

func (c *Client) DescribeDocumentSend(request *DescribeDocumentRequest) (*DescribeDocumentResponse, error) {
	statusCode, msg, err := c.DescribeDocumentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeDocumentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeDocumentWithContext(ctx context.Context, request *DescribeDocumentRequest) string {
	if request == nil {
		request = NewDescribeDocumentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocument")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeDocumentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeDocumentWithContextV2(ctx context.Context, request *DescribeDocumentRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeDocumentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocument")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeDocumentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeDocumentsRequest() (request *DescribeDocumentsRequest) {
	request = &DescribeDocumentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocuments")
	return
}

func NewDescribeDocumentsResponse() (response *DescribeDocumentsResponse) {
	response = &DescribeDocumentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeDocuments(request *DescribeDocumentsRequest) string {
	return c.DescribeDocumentsWithContext(context.Background(), request)
}

func (c *Client) DescribeDocumentsSend(request *DescribeDocumentsRequest) (*DescribeDocumentsResponse, error) {
	statusCode, msg, err := c.DescribeDocumentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeDocumentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeDocumentsWithContext(ctx context.Context, request *DescribeDocumentsRequest) string {
	if request == nil {
		request = NewDescribeDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeDocumentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeDocumentsWithContextV2(ctx context.Context, request *DescribeDocumentsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeDocumentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewImportDocumentsRequest() (request *ImportDocumentsRequest) {
	request = &ImportDocumentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ImportDocuments")
	return
}

func NewImportDocumentsResponse() (response *ImportDocumentsResponse) {
	response = &ImportDocumentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ImportDocuments(request *ImportDocumentsRequest) string {
	return c.ImportDocumentsWithContext(context.Background(), request)
}

func (c *Client) ImportDocumentsSend(request *ImportDocumentsRequest) (*ImportDocumentsResponse, error) {
	statusCode, msg, err := c.ImportDocumentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ImportDocumentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ImportDocumentsWithContext(ctx context.Context, request *ImportDocumentsRequest) string {
	if request == nil {
		request = NewImportDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ImportDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewImportDocumentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ImportDocumentsWithContextV2(ctx context.Context, request *ImportDocumentsRequest) (int, string, error) {
	if request == nil {
		request = NewImportDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ImportDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewImportDocumentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteKnowledgeBaseRequest() (request *DeleteKnowledgeBaseRequest) {
	request = &DeleteKnowledgeBaseRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteKnowledgeBase")
	return
}

func NewDeleteKnowledgeBaseResponse() (response *DeleteKnowledgeBaseResponse) {
	response = &DeleteKnowledgeBaseResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteKnowledgeBase(request *DeleteKnowledgeBaseRequest) string {
	return c.DeleteKnowledgeBaseWithContext(context.Background(), request)
}

func (c *Client) DeleteKnowledgeBaseSend(request *DeleteKnowledgeBaseRequest) (*DeleteKnowledgeBaseResponse, error) {
	statusCode, msg, err := c.DeleteKnowledgeBaseWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteKnowledgeBaseResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteKnowledgeBaseWithContext(ctx context.Context, request *DeleteKnowledgeBaseRequest) string {
	if request == nil {
		request = NewDeleteKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteKnowledgeBaseResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteKnowledgeBaseWithContextV2(ctx context.Context, request *DeleteKnowledgeBaseRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteKnowledgeBaseResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyKnowledgeBaseRequest() (request *ModifyKnowledgeBaseRequest) {
	request = &ModifyKnowledgeBaseRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyKnowledgeBase")
	return
}

func NewModifyKnowledgeBaseResponse() (response *ModifyKnowledgeBaseResponse) {
	response = &ModifyKnowledgeBaseResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyKnowledgeBase(request *ModifyKnowledgeBaseRequest) string {
	return c.ModifyKnowledgeBaseWithContext(context.Background(), request)
}

func (c *Client) ModifyKnowledgeBaseSend(request *ModifyKnowledgeBaseRequest) (*ModifyKnowledgeBaseResponse, error) {
	statusCode, msg, err := c.ModifyKnowledgeBaseWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyKnowledgeBaseResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyKnowledgeBaseWithContext(ctx context.Context, request *ModifyKnowledgeBaseRequest) string {
	if request == nil {
		request = NewModifyKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyKnowledgeBaseResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyKnowledgeBaseWithContextV2(ctx context.Context, request *ModifyKnowledgeBaseRequest) (int, string, error) {
	if request == nil {
		request = NewModifyKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyKnowledgeBaseResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeKnowledgeBaseRequest() (request *DescribeKnowledgeBaseRequest) {
	request = &DescribeKnowledgeBaseRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBase")
	return
}

func NewDescribeKnowledgeBaseResponse() (response *DescribeKnowledgeBaseResponse) {
	response = &DescribeKnowledgeBaseResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeKnowledgeBase(request *DescribeKnowledgeBaseRequest) string {
	return c.DescribeKnowledgeBaseWithContext(context.Background(), request)
}

func (c *Client) DescribeKnowledgeBaseSend(request *DescribeKnowledgeBaseRequest) (*DescribeKnowledgeBaseResponse, error) {
	statusCode, msg, err := c.DescribeKnowledgeBaseWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeKnowledgeBaseResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeKnowledgeBaseWithContext(ctx context.Context, request *DescribeKnowledgeBaseRequest) string {
	if request == nil {
		request = NewDescribeKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBaseResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeKnowledgeBaseWithContextV2(ctx context.Context, request *DescribeKnowledgeBaseRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBaseResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeKnowledgeBasesRequest() (request *DescribeKnowledgeBasesRequest) {
	request = &DescribeKnowledgeBasesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBases")
	return
}

func NewDescribeKnowledgeBasesResponse() (response *DescribeKnowledgeBasesResponse) {
	response = &DescribeKnowledgeBasesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeKnowledgeBases(request *DescribeKnowledgeBasesRequest) string {
	return c.DescribeKnowledgeBasesWithContext(context.Background(), request)
}

func (c *Client) DescribeKnowledgeBasesSend(request *DescribeKnowledgeBasesRequest) (*DescribeKnowledgeBasesResponse, error) {
	statusCode, msg, err := c.DescribeKnowledgeBasesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeKnowledgeBasesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeKnowledgeBasesWithContext(ctx context.Context, request *DescribeKnowledgeBasesRequest) string {
	if request == nil {
		request = NewDescribeKnowledgeBasesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBases")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBasesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeKnowledgeBasesWithContextV2(ctx context.Context, request *DescribeKnowledgeBasesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeKnowledgeBasesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeBases")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeBasesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateKnowledgeBaseRequest() (request *CreateKnowledgeBaseRequest) {
	request = &CreateKnowledgeBaseRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateKnowledgeBase")
	return
}

func NewCreateKnowledgeBaseResponse() (response *CreateKnowledgeBaseResponse) {
	response = &CreateKnowledgeBaseResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateKnowledgeBase(request *CreateKnowledgeBaseRequest) string {
	return c.CreateKnowledgeBaseWithContext(context.Background(), request)
}

func (c *Client) CreateKnowledgeBaseSend(request *CreateKnowledgeBaseRequest) (*CreateKnowledgeBaseResponse, error) {
	statusCode, msg, err := c.CreateKnowledgeBaseWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateKnowledgeBaseResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateKnowledgeBaseWithContext(ctx context.Context, request *CreateKnowledgeBaseRequest) string {
	if request == nil {
		request = NewCreateKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateKnowledgeBaseResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateKnowledgeBaseWithContextV2(ctx context.Context, request *CreateKnowledgeBaseRequest) (int, string, error) {
	if request == nil {
		request = NewCreateKnowledgeBaseRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateKnowledgeBase")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateKnowledgeBaseResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateMemorySdkRequest() (request *CreateMemorySdkRequest) {
	request = &CreateMemorySdkRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateMemorySdk")
	return
}

func NewCreateMemorySdkResponse() (response *CreateMemorySdkResponse) {
	response = &CreateMemorySdkResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateMemorySdk(request *CreateMemorySdkRequest) string {
	return c.CreateMemorySdkWithContext(context.Background(), request)
}

func (c *Client) CreateMemorySdkSend(request *CreateMemorySdkRequest) (*CreateMemorySdkResponse, error) {
	statusCode, msg, err := c.CreateMemorySdkWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateMemorySdkResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateMemorySdkWithContext(ctx context.Context, request *CreateMemorySdkRequest) string {
	if request == nil {
		request = NewCreateMemorySdkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMemorySdk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMemorySdkResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateMemorySdkWithContextV2(ctx context.Context, request *CreateMemorySdkRequest) (int, string, error) {
	if request == nil {
		request = NewCreateMemorySdkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMemorySdk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMemorySdkResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryMemorySdkRequest() (request *QueryMemorySdkRequest) {
	request = &QueryMemorySdkRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryMemorySdk")
	return
}

func NewQueryMemorySdkResponse() (response *QueryMemorySdkResponse) {
	response = &QueryMemorySdkResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryMemorySdk(request *QueryMemorySdkRequest) string {
	return c.QueryMemorySdkWithContext(context.Background(), request)
}

func (c *Client) QueryMemorySdkSend(request *QueryMemorySdkRequest) (*QueryMemorySdkResponse, error) {
	statusCode, msg, err := c.QueryMemorySdkWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryMemorySdkResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryMemorySdkWithContext(ctx context.Context, request *QueryMemorySdkRequest) string {
	if request == nil {
		request = NewQueryMemorySdkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemorySdk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemorySdkResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryMemorySdkWithContextV2(ctx context.Context, request *QueryMemorySdkRequest) (int, string, error) {
	if request == nil {
		request = NewQueryMemorySdkRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemorySdk")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemorySdkResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateMemoryCollectionRequest() (request *CreateMemoryCollectionRequest) {
	request = &CreateMemoryCollectionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateMemoryCollection")
	return
}

func NewCreateMemoryCollectionResponse() (response *CreateMemoryCollectionResponse) {
	response = &CreateMemoryCollectionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateMemoryCollection(request *CreateMemoryCollectionRequest) string {
	return c.CreateMemoryCollectionWithContext(context.Background(), request)
}

func (c *Client) CreateMemoryCollectionSend(request *CreateMemoryCollectionRequest) (*CreateMemoryCollectionResponse, error) {
	statusCode, msg, err := c.CreateMemoryCollectionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateMemoryCollectionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateMemoryCollectionWithContext(ctx context.Context, request *CreateMemoryCollectionRequest) string {
	if request == nil {
		request = NewCreateMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMemoryCollectionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateMemoryCollectionWithContextV2(ctx context.Context, request *CreateMemoryCollectionRequest) (int, string, error) {
	if request == nil {
		request = NewCreateMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMemoryCollectionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetMemoryCollectionRequest() (request *GetMemoryCollectionRequest) {
	request = &GetMemoryCollectionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryCollection")
	return
}

func NewGetMemoryCollectionResponse() (response *GetMemoryCollectionResponse) {
	response = &GetMemoryCollectionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetMemoryCollection(request *GetMemoryCollectionRequest) string {
	return c.GetMemoryCollectionWithContext(context.Background(), request)
}

func (c *Client) GetMemoryCollectionSend(request *GetMemoryCollectionRequest) (*GetMemoryCollectionResponse, error) {
	statusCode, msg, err := c.GetMemoryCollectionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetMemoryCollectionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetMemoryCollectionWithContext(ctx context.Context, request *GetMemoryCollectionRequest) string {
	if request == nil {
		request = NewGetMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetMemoryCollectionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetMemoryCollectionWithContextV2(ctx context.Context, request *GetMemoryCollectionRequest) (int, string, error) {
	if request == nil {
		request = NewGetMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetMemoryCollectionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListMemoryCollectionsRequest() (request *ListMemoryCollectionsRequest) {
	request = &ListMemoryCollectionsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListMemoryCollections")
	return
}

func NewListMemoryCollectionsResponse() (response *ListMemoryCollectionsResponse) {
	response = &ListMemoryCollectionsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListMemoryCollections(request *ListMemoryCollectionsRequest) string {
	return c.ListMemoryCollectionsWithContext(context.Background(), request)
}

func (c *Client) ListMemoryCollectionsSend(request *ListMemoryCollectionsRequest) (*ListMemoryCollectionsResponse, error) {
	statusCode, msg, err := c.ListMemoryCollectionsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListMemoryCollectionsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListMemoryCollectionsWithContext(ctx context.Context, request *ListMemoryCollectionsRequest) string {
	if request == nil {
		request = NewListMemoryCollectionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemoryCollections")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemoryCollectionsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListMemoryCollectionsWithContextV2(ctx context.Context, request *ListMemoryCollectionsRequest) (int, string, error) {
	if request == nil {
		request = NewListMemoryCollectionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemoryCollections")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemoryCollectionsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteMemoryCollectionRequest() (request *DeleteMemoryCollectionRequest) {
	request = &DeleteMemoryCollectionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemoryCollection")
	return
}

func NewDeleteMemoryCollectionResponse() (response *DeleteMemoryCollectionResponse) {
	response = &DeleteMemoryCollectionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteMemoryCollection(request *DeleteMemoryCollectionRequest) string {
	return c.DeleteMemoryCollectionWithContext(context.Background(), request)
}

func (c *Client) DeleteMemoryCollectionSend(request *DeleteMemoryCollectionRequest) (*DeleteMemoryCollectionResponse, error) {
	statusCode, msg, err := c.DeleteMemoryCollectionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteMemoryCollectionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteMemoryCollectionWithContext(ctx context.Context, request *DeleteMemoryCollectionRequest) string {
	if request == nil {
		request = NewDeleteMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMemoryCollectionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteMemoryCollectionWithContextV2(ctx context.Context, request *DeleteMemoryCollectionRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMemoryCollectionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetMemoryBaseServiceRequest() (request *GetMemoryBaseServiceRequest) {
	request = &GetMemoryBaseServiceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryBaseService")
	return
}

func NewGetMemoryBaseServiceResponse() (response *GetMemoryBaseServiceResponse) {
	response = &GetMemoryBaseServiceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetMemoryBaseService(request *GetMemoryBaseServiceRequest) string {
	return c.GetMemoryBaseServiceWithContext(context.Background(), request)
}

func (c *Client) GetMemoryBaseServiceSend(request *GetMemoryBaseServiceRequest) (*GetMemoryBaseServiceResponse, error) {
	statusCode, msg, err := c.GetMemoryBaseServiceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetMemoryBaseServiceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetMemoryBaseServiceWithContext(ctx context.Context, request *GetMemoryBaseServiceRequest) string {
	if request == nil {
		request = NewGetMemoryBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetMemoryBaseServiceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetMemoryBaseServiceWithContextV2(ctx context.Context, request *GetMemoryBaseServiceRequest) (int, string, error) {
	if request == nil {
		request = NewGetMemoryBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMemoryBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetMemoryBaseServiceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewActivateMemoryBaseServiceRequest() (request *ActivateMemoryBaseServiceRequest) {
	request = &ActivateMemoryBaseServiceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ActivateMemoryBaseService")
	return
}

func NewActivateMemoryBaseServiceResponse() (response *ActivateMemoryBaseServiceResponse) {
	response = &ActivateMemoryBaseServiceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ActivateMemoryBaseService(request *ActivateMemoryBaseServiceRequest) string {
	return c.ActivateMemoryBaseServiceWithContext(context.Background(), request)
}

func (c *Client) ActivateMemoryBaseServiceSend(request *ActivateMemoryBaseServiceRequest) (*ActivateMemoryBaseServiceResponse, error) {
	statusCode, msg, err := c.ActivateMemoryBaseServiceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ActivateMemoryBaseServiceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ActivateMemoryBaseServiceWithContext(ctx context.Context, request *ActivateMemoryBaseServiceRequest) string {
	if request == nil {
		request = NewActivateMemoryBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateMemoryBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateMemoryBaseServiceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ActivateMemoryBaseServiceWithContextV2(ctx context.Context, request *ActivateMemoryBaseServiceRequest) (int, string, error) {
	if request == nil {
		request = NewActivateMemoryBaseServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateMemoryBaseService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateMemoryBaseServiceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateMemoryCollectionRequest() (request *UpdateMemoryCollectionRequest) {
	request = &UpdateMemoryCollectionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemoryCollection")
	return
}

func NewUpdateMemoryCollectionResponse() (response *UpdateMemoryCollectionResponse) {
	response = &UpdateMemoryCollectionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateMemoryCollection(request *UpdateMemoryCollectionRequest) string {
	return c.UpdateMemoryCollectionWithContext(context.Background(), request)
}

func (c *Client) UpdateMemoryCollectionSend(request *UpdateMemoryCollectionRequest) (*UpdateMemoryCollectionResponse, error) {
	statusCode, msg, err := c.UpdateMemoryCollectionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateMemoryCollectionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateMemoryCollectionWithContext(ctx context.Context, request *UpdateMemoryCollectionRequest) string {
	if request == nil {
		request = NewUpdateMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMemoryCollectionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateMemoryCollectionWithContextV2(ctx context.Context, request *UpdateMemoryCollectionRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateMemoryCollectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemoryCollection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMemoryCollectionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteMcpServerRequest() (request *DeleteMcpServerRequest) {
	request = &DeleteMcpServerRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteMcpServer")
	return
}

func NewDeleteMcpServerResponse() (response *DeleteMcpServerResponse) {
	response = &DeleteMcpServerResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteMcpServer(request *DeleteMcpServerRequest) string {
	return c.DeleteMcpServerWithContext(context.Background(), request)
}

func (c *Client) DeleteMcpServerSend(request *DeleteMcpServerRequest) (*DeleteMcpServerResponse, error) {
	statusCode, msg, err := c.DeleteMcpServerWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteMcpServerResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteMcpServerWithContext(ctx context.Context, request *DeleteMcpServerRequest) string {
	if request == nil {
		request = NewDeleteMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMcpServerResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteMcpServerWithContextV2(ctx context.Context, request *DeleteMcpServerRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMcpServerResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyMcpServerRequest() (request *ModifyMcpServerRequest) {
	request = &ModifyMcpServerRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyMcpServer")
	return
}

func NewModifyMcpServerResponse() (response *ModifyMcpServerResponse) {
	response = &ModifyMcpServerResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyMcpServer(request *ModifyMcpServerRequest) string {
	return c.ModifyMcpServerWithContext(context.Background(), request)
}

func (c *Client) ModifyMcpServerSend(request *ModifyMcpServerRequest) (*ModifyMcpServerResponse, error) {
	statusCode, msg, err := c.ModifyMcpServerWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyMcpServerResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyMcpServerWithContext(ctx context.Context, request *ModifyMcpServerRequest) string {
	if request == nil {
		request = NewModifyMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyMcpServerResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyMcpServerWithContextV2(ctx context.Context, request *ModifyMcpServerRequest) (int, string, error) {
	if request == nil {
		request = NewModifyMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyMcpServerResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateMcpServerRequest() (request *CreateMcpServerRequest) {
	request = &CreateMcpServerRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateMcpServer")
	return
}

func NewCreateMcpServerResponse() (response *CreateMcpServerResponse) {
	response = &CreateMcpServerResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateMcpServer(request *CreateMcpServerRequest) string {
	return c.CreateMcpServerWithContext(context.Background(), request)
}

func (c *Client) CreateMcpServerSend(request *CreateMcpServerRequest) (*CreateMcpServerResponse, error) {
	statusCode, msg, err := c.CreateMcpServerWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateMcpServerResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateMcpServerWithContext(ctx context.Context, request *CreateMcpServerRequest) string {
	if request == nil {
		request = NewCreateMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMcpServerResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateMcpServerWithContextV2(ctx context.Context, request *CreateMcpServerRequest) (int, string, error) {
	if request == nil {
		request = NewCreateMcpServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMcpServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMcpServerResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMcpServersRequest() (request *DescribeMcpServersRequest) {
	request = &DescribeMcpServersRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpServers")
	return
}

func NewDescribeMcpServersResponse() (response *DescribeMcpServersResponse) {
	response = &DescribeMcpServersResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMcpServers(request *DescribeMcpServersRequest) string {
	return c.DescribeMcpServersWithContext(context.Background(), request)
}

func (c *Client) DescribeMcpServersSend(request *DescribeMcpServersRequest) (*DescribeMcpServersResponse, error) {
	statusCode, msg, err := c.DescribeMcpServersWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMcpServersResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMcpServersWithContext(ctx context.Context, request *DescribeMcpServersRequest) string {
	if request == nil {
		request = NewDescribeMcpServersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpServers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpServersResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMcpServersWithContextV2(ctx context.Context, request *DescribeMcpServersRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMcpServersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpServers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpServersResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMcpOfficialServersRequest() (request *DescribeMcpOfficialServersRequest) {
	request = &DescribeMcpOfficialServersRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpOfficialServers")
	return
}

func NewDescribeMcpOfficialServersResponse() (response *DescribeMcpOfficialServersResponse) {
	response = &DescribeMcpOfficialServersResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMcpOfficialServers(request *DescribeMcpOfficialServersRequest) string {
	return c.DescribeMcpOfficialServersWithContext(context.Background(), request)
}

func (c *Client) DescribeMcpOfficialServersSend(request *DescribeMcpOfficialServersRequest) (*DescribeMcpOfficialServersResponse, error) {
	statusCode, msg, err := c.DescribeMcpOfficialServersWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMcpOfficialServersResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMcpOfficialServersWithContext(ctx context.Context, request *DescribeMcpOfficialServersRequest) string {
	if request == nil {
		request = NewDescribeMcpOfficialServersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpOfficialServers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpOfficialServersResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMcpOfficialServersWithContextV2(ctx context.Context, request *DescribeMcpOfficialServersRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMcpOfficialServersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpOfficialServers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpOfficialServersResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeactivateMcpOfficialServerRequest() (request *DeactivateMcpOfficialServerRequest) {
	request = &DeactivateMcpOfficialServerRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeactivateMcpOfficialServer")
	return
}

func NewDeactivateMcpOfficialServerResponse() (response *DeactivateMcpOfficialServerResponse) {
	response = &DeactivateMcpOfficialServerResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeactivateMcpOfficialServer(request *DeactivateMcpOfficialServerRequest) string {
	return c.DeactivateMcpOfficialServerWithContext(context.Background(), request)
}

func (c *Client) DeactivateMcpOfficialServerSend(request *DeactivateMcpOfficialServerRequest) (*DeactivateMcpOfficialServerResponse, error) {
	statusCode, msg, err := c.DeactivateMcpOfficialServerWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeactivateMcpOfficialServerResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeactivateMcpOfficialServerWithContext(ctx context.Context, request *DeactivateMcpOfficialServerRequest) string {
	if request == nil {
		request = NewDeactivateMcpOfficialServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeactivateMcpOfficialServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeactivateMcpOfficialServerResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeactivateMcpOfficialServerWithContextV2(ctx context.Context, request *DeactivateMcpOfficialServerRequest) (int, string, error) {
	if request == nil {
		request = NewDeactivateMcpOfficialServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeactivateMcpOfficialServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeactivateMcpOfficialServerResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewActivateMcpOfficialServerRequest() (request *ActivateMcpOfficialServerRequest) {
	request = &ActivateMcpOfficialServerRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ActivateMcpOfficialServer")
	return
}

func NewActivateMcpOfficialServerResponse() (response *ActivateMcpOfficialServerResponse) {
	response = &ActivateMcpOfficialServerResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ActivateMcpOfficialServer(request *ActivateMcpOfficialServerRequest) string {
	return c.ActivateMcpOfficialServerWithContext(context.Background(), request)
}

func (c *Client) ActivateMcpOfficialServerSend(request *ActivateMcpOfficialServerRequest) (*ActivateMcpOfficialServerResponse, error) {
	statusCode, msg, err := c.ActivateMcpOfficialServerWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ActivateMcpOfficialServerResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ActivateMcpOfficialServerWithContext(ctx context.Context, request *ActivateMcpOfficialServerRequest) string {
	if request == nil {
		request = NewActivateMcpOfficialServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateMcpOfficialServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateMcpOfficialServerResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ActivateMcpOfficialServerWithContextV2(ctx context.Context, request *ActivateMcpOfficialServerRequest) (int, string, error) {
	if request == nil {
		request = NewActivateMcpOfficialServerRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateMcpOfficialServer")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateMcpOfficialServerResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMcpSquaresRequest() (request *DescribeMcpSquaresRequest) {
	request = &DescribeMcpSquaresRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpSquares")
	return
}

func NewDescribeMcpSquaresResponse() (response *DescribeMcpSquaresResponse) {
	response = &DescribeMcpSquaresResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMcpSquares(request *DescribeMcpSquaresRequest) string {
	return c.DescribeMcpSquaresWithContext(context.Background(), request)
}

func (c *Client) DescribeMcpSquaresSend(request *DescribeMcpSquaresRequest) (*DescribeMcpSquaresResponse, error) {
	statusCode, msg, err := c.DescribeMcpSquaresWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMcpSquaresResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMcpSquaresWithContext(ctx context.Context, request *DescribeMcpSquaresRequest) string {
	if request == nil {
		request = NewDescribeMcpSquaresRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpSquares")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpSquaresResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMcpSquaresWithContextV2(ctx context.Context, request *DescribeMcpSquaresRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMcpSquaresRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpSquares")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeMcpSquaresResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetMcpOfficialServerDetailRequest() (request *GetMcpOfficialServerDetailRequest) {
	request = &GetMcpOfficialServerDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetMcpOfficialServerDetail")
	return
}

func NewGetMcpOfficialServerDetailResponse() (response *GetMcpOfficialServerDetailResponse) {
	response = &GetMcpOfficialServerDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetMcpOfficialServerDetail(request *GetMcpOfficialServerDetailRequest) string {
	return c.GetMcpOfficialServerDetailWithContext(context.Background(), request)
}

func (c *Client) GetMcpOfficialServerDetailSend(request *GetMcpOfficialServerDetailRequest) (*GetMcpOfficialServerDetailResponse, error) {
	statusCode, msg, err := c.GetMcpOfficialServerDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetMcpOfficialServerDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetMcpOfficialServerDetailWithContext(ctx context.Context, request *GetMcpOfficialServerDetailRequest) string {
	if request == nil {
		request = NewGetMcpOfficialServerDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpOfficialServerDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpOfficialServerDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetMcpOfficialServerDetailWithContextV2(ctx context.Context, request *GetMcpOfficialServerDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetMcpOfficialServerDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpOfficialServerDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpOfficialServerDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetMcpServerDetailRequest() (request *GetMcpServerDetailRequest) {
	request = &GetMcpServerDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetMcpServerDetail")
	return
}

func NewGetMcpServerDetailResponse() (response *GetMcpServerDetailResponse) {
	response = &GetMcpServerDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetMcpServerDetail(request *GetMcpServerDetailRequest) string {
	return c.GetMcpServerDetailWithContext(context.Background(), request)
}

func (c *Client) GetMcpServerDetailSend(request *GetMcpServerDetailRequest) (*GetMcpServerDetailResponse, error) {
	statusCode, msg, err := c.GetMcpServerDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetMcpServerDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetMcpServerDetailWithContext(ctx context.Context, request *GetMcpServerDetailRequest) string {
	if request == nil {
		request = NewGetMcpServerDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpServerDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpServerDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetMcpServerDetailWithContextV2(ctx context.Context, request *GetMcpServerDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetMcpServerDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpServerDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpServerDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetMcpSquareDetailRequest() (request *GetMcpSquareDetailRequest) {
	request = &GetMcpSquareDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetMcpSquareDetail")
	return
}

func NewGetMcpSquareDetailResponse() (response *GetMcpSquareDetailResponse) {
	response = &GetMcpSquareDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetMcpSquareDetail(request *GetMcpSquareDetailRequest) string {
	return c.GetMcpSquareDetailWithContext(context.Background(), request)
}

func (c *Client) GetMcpSquareDetailSend(request *GetMcpSquareDetailRequest) (*GetMcpSquareDetailResponse, error) {
	statusCode, msg, err := c.GetMcpSquareDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetMcpSquareDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetMcpSquareDetailWithContext(ctx context.Context, request *GetMcpSquareDetailRequest) string {
	if request == nil {
		request = NewGetMcpSquareDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpSquareDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpSquareDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetMcpSquareDetailWithContextV2(ctx context.Context, request *GetMcpSquareDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetMcpSquareDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetMcpSquareDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetMcpSquareDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSessionsRequest() (request *ListSessionsRequest) {
	request = &ListSessionsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSessions")
	return
}

func NewListSessionsResponse() (response *ListSessionsResponse) {
	response = &ListSessionsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSessions(request *ListSessionsRequest) string {
	return c.ListSessionsWithContext(context.Background(), request)
}

func (c *Client) ListSessionsSend(request *ListSessionsRequest) (*ListSessionsResponse, error) {
	statusCode, msg, err := c.ListSessionsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSessionsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSessionsWithContext(ctx context.Context, request *ListSessionsRequest) string {
	if request == nil {
		request = NewListSessionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSessions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListSessionsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSessionsWithContextV2(ctx context.Context, request *ListSessionsRequest) (int, string, error) {
	if request == nil {
		request = NewListSessionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSessions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListSessionsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddSessionRequest() (request *AddSessionRequest) {
	request = &AddSessionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddSession")
	return
}

func NewAddSessionResponse() (response *AddSessionResponse) {
	response = &AddSessionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddSession(request *AddSessionRequest) string {
	return c.AddSessionWithContext(context.Background(), request)
}

func (c *Client) AddSessionSend(request *AddSessionRequest) (*AddSessionResponse, error) {
	statusCode, msg, err := c.AddSessionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddSessionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddSessionWithContext(ctx context.Context, request *AddSessionRequest) string {
	if request == nil {
		request = NewAddSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddSessionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddSessionWithContextV2(ctx context.Context, request *AddSessionRequest) (int, string, error) {
	if request == nil {
		request = NewAddSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddSessionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryMemoryCollectionMetricsRequest() (request *QueryMemoryCollectionMetricsRequest) {
	request = &QueryMemoryCollectionMetricsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionMetrics")
	return
}

func NewQueryMemoryCollectionMetricsResponse() (response *QueryMemoryCollectionMetricsResponse) {
	response = &QueryMemoryCollectionMetricsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryMemoryCollectionMetrics(request *QueryMemoryCollectionMetricsRequest) string {
	return c.QueryMemoryCollectionMetricsWithContext(context.Background(), request)
}

func (c *Client) QueryMemoryCollectionMetricsSend(request *QueryMemoryCollectionMetricsRequest) (*QueryMemoryCollectionMetricsResponse, error) {
	statusCode, msg, err := c.QueryMemoryCollectionMetricsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryMemoryCollectionMetricsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryMemoryCollectionMetricsWithContext(ctx context.Context, request *QueryMemoryCollectionMetricsRequest) string {
	if request == nil {
		request = NewQueryMemoryCollectionMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryCollectionMetricsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryMemoryCollectionMetricsWithContextV2(ctx context.Context, request *QueryMemoryCollectionMetricsRequest) (int, string, error) {
	if request == nil {
		request = NewQueryMemoryCollectionMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryCollectionMetricsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQuerySessionMemoriesRequest() (request *QuerySessionMemoriesRequest) {
	request = &QuerySessionMemoriesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QuerySessionMemories")
	return
}

func NewQuerySessionMemoriesResponse() (response *QuerySessionMemoriesResponse) {
	response = &QuerySessionMemoriesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QuerySessionMemories(request *QuerySessionMemoriesRequest) string {
	return c.QuerySessionMemoriesWithContext(context.Background(), request)
}

func (c *Client) QuerySessionMemoriesSend(request *QuerySessionMemoriesRequest) (*QuerySessionMemoriesResponse, error) {
	statusCode, msg, err := c.QuerySessionMemoriesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QuerySessionMemoriesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QuerySessionMemoriesWithContext(ctx context.Context, request *QuerySessionMemoriesRequest) string {
	if request == nil {
		request = NewQuerySessionMemoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QuerySessionMemories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQuerySessionMemoriesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QuerySessionMemoriesWithContextV2(ctx context.Context, request *QuerySessionMemoriesRequest) (int, string, error) {
	if request == nil {
		request = NewQuerySessionMemoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QuerySessionMemories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQuerySessionMemoriesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRetrieveHistoriesRequest() (request *RetrieveHistoriesRequest) {
	request = &RetrieveHistoriesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RetrieveHistories")
	return
}

func NewRetrieveHistoriesResponse() (response *RetrieveHistoriesResponse) {
	response = &RetrieveHistoriesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RetrieveHistories(request *RetrieveHistoriesRequest) string {
	return c.RetrieveHistoriesWithContext(context.Background(), request)
}

func (c *Client) RetrieveHistoriesSend(request *RetrieveHistoriesRequest) (*RetrieveHistoriesResponse, error) {
	statusCode, msg, err := c.RetrieveHistoriesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RetrieveHistoriesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RetrieveHistoriesWithContext(ctx context.Context, request *RetrieveHistoriesRequest) string {
	if request == nil {
		request = NewRetrieveHistoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RetrieveHistories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRetrieveHistoriesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RetrieveHistoriesWithContextV2(ctx context.Context, request *RetrieveHistoriesRequest) (int, string, error) {
	if request == nil {
		request = NewRetrieveHistoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RetrieveHistories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRetrieveHistoriesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewReindexDocumentsRequest() (request *ReindexDocumentsRequest) {
	request = &ReindexDocumentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ReindexDocuments")
	return
}

func NewReindexDocumentsResponse() (response *ReindexDocumentsResponse) {
	response = &ReindexDocumentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ReindexDocuments(request *ReindexDocumentsRequest) string {
	return c.ReindexDocumentsWithContext(context.Background(), request)
}

func (c *Client) ReindexDocumentsSend(request *ReindexDocumentsRequest) (*ReindexDocumentsResponse, error) {
	statusCode, msg, err := c.ReindexDocumentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ReindexDocumentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ReindexDocumentsWithContext(ctx context.Context, request *ReindexDocumentsRequest) string {
	if request == nil {
		request = NewReindexDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ReindexDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewReindexDocumentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ReindexDocumentsWithContextV2(ctx context.Context, request *ReindexDocumentsRequest) (int, string, error) {
	if request == nil {
		request = NewReindexDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ReindexDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewReindexDocumentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyDocumentStatusRequest() (request *ModifyDocumentStatusRequest) {
	request = &ModifyDocumentStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyDocumentStatus")
	return
}

func NewModifyDocumentStatusResponse() (response *ModifyDocumentStatusResponse) {
	response = &ModifyDocumentStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyDocumentStatus(request *ModifyDocumentStatusRequest) string {
	return c.ModifyDocumentStatusWithContext(context.Background(), request)
}

func (c *Client) ModifyDocumentStatusSend(request *ModifyDocumentStatusRequest) (*ModifyDocumentStatusResponse, error) {
	statusCode, msg, err := c.ModifyDocumentStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyDocumentStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyDocumentStatusWithContext(ctx context.Context, request *ModifyDocumentStatusRequest) string {
	if request == nil {
		request = NewModifyDocumentStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyDocumentStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyDocumentStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyDocumentStatusWithContextV2(ctx context.Context, request *ModifyDocumentStatusRequest) (int, string, error) {
	if request == nil {
		request = NewModifyDocumentStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyDocumentStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyDocumentStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetApiDetailRequest() (request *GetApiDetailRequest) {
	request = &GetApiDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetApiDetail")
	return
}

func NewGetApiDetailResponse() (response *GetApiDetailResponse) {
	response = &GetApiDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetApiDetail(request *GetApiDetailRequest) string {
	return c.GetApiDetailWithContext(context.Background(), request)
}

func (c *Client) GetApiDetailSend(request *GetApiDetailRequest) (*GetApiDetailResponse, error) {
	statusCode, msg, err := c.GetApiDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetApiDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetApiDetailWithContext(ctx context.Context, request *GetApiDetailRequest) string {
	if request == nil {
		request = NewGetApiDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetApiDetailWithContextV2(ctx context.Context, request *GetApiDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetApiDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetApiOverviewRequest() (request *GetApiOverviewRequest) {
	request = &GetApiOverviewRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetApiOverview")
	return
}

func NewGetApiOverviewResponse() (response *GetApiOverviewResponse) {
	response = &GetApiOverviewResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetApiOverview(request *GetApiOverviewRequest) string {
	return c.GetApiOverviewWithContext(context.Background(), request)
}

func (c *Client) GetApiOverviewSend(request *GetApiOverviewRequest) (*GetApiOverviewResponse, error) {
	statusCode, msg, err := c.GetApiOverviewWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetApiOverviewResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetApiOverviewWithContext(ctx context.Context, request *GetApiOverviewRequest) string {
	if request == nil {
		request = NewGetApiOverviewRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiOverview")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiOverviewResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetApiOverviewWithContextV2(ctx context.Context, request *GetApiOverviewRequest) (int, string, error) {
	if request == nil {
		request = NewGetApiOverviewRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiOverview")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiOverviewResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetProductListRequest() (request *GetProductListRequest) {
	request = &GetProductListRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetProductList")
	return
}

func NewGetProductListResponse() (response *GetProductListResponse) {
	response = &GetProductListResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetProductList(request *GetProductListRequest) string {
	return c.GetProductListWithContext(context.Background(), request)
}

func (c *Client) GetProductListSend(request *GetProductListRequest) (*GetProductListResponse, error) {
	statusCode, msg, err := c.GetProductListWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetProductListResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetProductListWithContext(ctx context.Context, request *GetProductListRequest) string {
	if request == nil {
		request = NewGetProductListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetProductList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetProductListResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetProductListWithContextV2(ctx context.Context, request *GetProductListRequest) (int, string, error) {
	if request == nil {
		request = NewGetProductListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetProductList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetProductListResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMcpRuntimeMetricsRequest() (request *DescribeMcpRuntimeMetricsRequest) {
	request = &DescribeMcpRuntimeMetricsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeMetrics")
	return
}

func NewDescribeMcpRuntimeMetricsResponse() (response *DescribeMcpRuntimeMetricsResponse) {
	response = &DescribeMcpRuntimeMetricsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMcpRuntimeMetrics(request *DescribeMcpRuntimeMetricsRequest) string {
	return c.DescribeMcpRuntimeMetricsWithContext(context.Background(), request)
}

func (c *Client) DescribeMcpRuntimeMetricsSend(request *DescribeMcpRuntimeMetricsRequest) (*DescribeMcpRuntimeMetricsResponse, error) {
	statusCode, msg, err := c.DescribeMcpRuntimeMetricsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMcpRuntimeMetricsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMcpRuntimeMetricsWithContext(ctx context.Context, request *DescribeMcpRuntimeMetricsRequest) string {
	if request == nil {
		request = NewDescribeMcpRuntimeMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMcpRuntimeMetricsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMcpRuntimeMetricsWithContextV2(ctx context.Context, request *DescribeMcpRuntimeMetricsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMcpRuntimeMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMcpRuntimeMetricsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryMcpMetricsRequest() (request *QueryMcpMetricsRequest) {
	request = &QueryMcpMetricsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryMcpMetrics")
	return
}

func NewQueryMcpMetricsResponse() (response *QueryMcpMetricsResponse) {
	response = &QueryMcpMetricsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryMcpMetrics(request *QueryMcpMetricsRequest) string {
	return c.QueryMcpMetricsWithContext(context.Background(), request)
}

func (c *Client) QueryMcpMetricsSend(request *QueryMcpMetricsRequest) (*QueryMcpMetricsResponse, error) {
	statusCode, msg, err := c.QueryMcpMetricsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryMcpMetricsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryMcpMetricsWithContext(ctx context.Context, request *QueryMcpMetricsRequest) string {
	if request == nil {
		request = NewQueryMcpMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMcpMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMcpMetricsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryMcpMetricsWithContextV2(ctx context.Context, request *QueryMcpMetricsRequest) (int, string, error) {
	if request == nil {
		request = NewQueryMcpMetricsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMcpMetrics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMcpMetricsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryMemoryCollectionSkillsRequest() (request *QueryMemoryCollectionSkillsRequest) {
	request = &QueryMemoryCollectionSkillsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionSkills")
	return
}

func NewQueryMemoryCollectionSkillsResponse() (response *QueryMemoryCollectionSkillsResponse) {
	response = &QueryMemoryCollectionSkillsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryMemoryCollectionSkills(request *QueryMemoryCollectionSkillsRequest) string {
	return c.QueryMemoryCollectionSkillsWithContext(context.Background(), request)
}

func (c *Client) QueryMemoryCollectionSkillsSend(request *QueryMemoryCollectionSkillsRequest) (*QueryMemoryCollectionSkillsResponse, error) {
	statusCode, msg, err := c.QueryMemoryCollectionSkillsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryMemoryCollectionSkillsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryMemoryCollectionSkillsWithContext(ctx context.Context, request *QueryMemoryCollectionSkillsRequest) string {
	if request == nil {
		request = NewQueryMemoryCollectionSkillsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionSkills")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryCollectionSkillsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryMemoryCollectionSkillsWithContextV2(ctx context.Context, request *QueryMemoryCollectionSkillsRequest) (int, string, error) {
	if request == nil {
		request = NewQueryMemoryCollectionSkillsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryCollectionSkills")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryCollectionSkillsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeKnowledgeTokenMonitorRequest() (request *DescribeKnowledgeTokenMonitorRequest) {
	request = &DescribeKnowledgeTokenMonitorRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeTokenMonitor")
	return
}

func NewDescribeKnowledgeTokenMonitorResponse() (response *DescribeKnowledgeTokenMonitorResponse) {
	response = &DescribeKnowledgeTokenMonitorResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeKnowledgeTokenMonitor(request *DescribeKnowledgeTokenMonitorRequest) string {
	return c.DescribeKnowledgeTokenMonitorWithContext(context.Background(), request)
}

func (c *Client) DescribeKnowledgeTokenMonitorSend(request *DescribeKnowledgeTokenMonitorRequest) (*DescribeKnowledgeTokenMonitorResponse, error) {
	statusCode, msg, err := c.DescribeKnowledgeTokenMonitorWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeKnowledgeTokenMonitorResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeKnowledgeTokenMonitorWithContext(ctx context.Context, request *DescribeKnowledgeTokenMonitorRequest) string {
	if request == nil {
		request = NewDescribeKnowledgeTokenMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeTokenMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeTokenMonitorResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeKnowledgeTokenMonitorWithContextV2(ctx context.Context, request *DescribeKnowledgeTokenMonitorRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeKnowledgeTokenMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeTokenMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeTokenMonitorResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeKnowledgeStorageMonitorRequest() (request *DescribeKnowledgeStorageMonitorRequest) {
	request = &DescribeKnowledgeStorageMonitorRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeStorageMonitor")
	return
}

func NewDescribeKnowledgeStorageMonitorResponse() (response *DescribeKnowledgeStorageMonitorResponse) {
	response = &DescribeKnowledgeStorageMonitorResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeKnowledgeStorageMonitor(request *DescribeKnowledgeStorageMonitorRequest) string {
	return c.DescribeKnowledgeStorageMonitorWithContext(context.Background(), request)
}

func (c *Client) DescribeKnowledgeStorageMonitorSend(request *DescribeKnowledgeStorageMonitorRequest) (*DescribeKnowledgeStorageMonitorResponse, error) {
	statusCode, msg, err := c.DescribeKnowledgeStorageMonitorWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeKnowledgeStorageMonitorResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeKnowledgeStorageMonitorWithContext(ctx context.Context, request *DescribeKnowledgeStorageMonitorRequest) string {
	if request == nil {
		request = NewDescribeKnowledgeStorageMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeStorageMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeStorageMonitorResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeKnowledgeStorageMonitorWithContextV2(ctx context.Context, request *DescribeKnowledgeStorageMonitorRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeKnowledgeStorageMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeKnowledgeStorageMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeKnowledgeStorageMonitorResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMcpRuntimeLogsRequest() (request *DescribeMcpRuntimeLogsRequest) {
	request = &DescribeMcpRuntimeLogsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeLogs")
	return
}

func NewDescribeMcpRuntimeLogsResponse() (response *DescribeMcpRuntimeLogsResponse) {
	response = &DescribeMcpRuntimeLogsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMcpRuntimeLogs(request *DescribeMcpRuntimeLogsRequest) string {
	return c.DescribeMcpRuntimeLogsWithContext(context.Background(), request)
}

func (c *Client) DescribeMcpRuntimeLogsSend(request *DescribeMcpRuntimeLogsRequest) (*DescribeMcpRuntimeLogsResponse, error) {
	statusCode, msg, err := c.DescribeMcpRuntimeLogsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMcpRuntimeLogsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMcpRuntimeLogsWithContext(ctx context.Context, request *DescribeMcpRuntimeLogsRequest) string {
	if request == nil {
		request = NewDescribeMcpRuntimeLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMcpRuntimeLogsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMcpRuntimeLogsWithContextV2(ctx context.Context, request *DescribeMcpRuntimeLogsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMcpRuntimeLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMcpRuntimeLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMcpRuntimeLogsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemoryTokenMonitorRequest() (request *DescribeMemoryTokenMonitorRequest) {
	request = &DescribeMemoryTokenMonitorRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryTokenMonitor")
	return
}

func NewDescribeMemoryTokenMonitorResponse() (response *DescribeMemoryTokenMonitorResponse) {
	response = &DescribeMemoryTokenMonitorResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemoryTokenMonitor(request *DescribeMemoryTokenMonitorRequest) string {
	return c.DescribeMemoryTokenMonitorWithContext(context.Background(), request)
}

func (c *Client) DescribeMemoryTokenMonitorSend(request *DescribeMemoryTokenMonitorRequest) (*DescribeMemoryTokenMonitorResponse, error) {
	statusCode, msg, err := c.DescribeMemoryTokenMonitorWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemoryTokenMonitorResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemoryTokenMonitorWithContext(ctx context.Context, request *DescribeMemoryTokenMonitorRequest) string {
	if request == nil {
		request = NewDescribeMemoryTokenMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryTokenMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemoryTokenMonitorResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemoryTokenMonitorWithContextV2(ctx context.Context, request *DescribeMemoryTokenMonitorRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemoryTokenMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryTokenMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemoryTokenMonitorResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemoryStorageMonitorRequest() (request *DescribeMemoryStorageMonitorRequest) {
	request = &DescribeMemoryStorageMonitorRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryStorageMonitor")
	return
}

func NewDescribeMemoryStorageMonitorResponse() (response *DescribeMemoryStorageMonitorResponse) {
	response = &DescribeMemoryStorageMonitorResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemoryStorageMonitor(request *DescribeMemoryStorageMonitorRequest) string {
	return c.DescribeMemoryStorageMonitorWithContext(context.Background(), request)
}

func (c *Client) DescribeMemoryStorageMonitorSend(request *DescribeMemoryStorageMonitorRequest) (*DescribeMemoryStorageMonitorResponse, error) {
	statusCode, msg, err := c.DescribeMemoryStorageMonitorWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemoryStorageMonitorResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemoryStorageMonitorWithContext(ctx context.Context, request *DescribeMemoryStorageMonitorRequest) string {
	if request == nil {
		request = NewDescribeMemoryStorageMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryStorageMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemoryStorageMonitorResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemoryStorageMonitorWithContextV2(ctx context.Context, request *DescribeMemoryStorageMonitorRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemoryStorageMonitorRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemoryStorageMonitor")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemoryStorageMonitorResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListMemoriesRequest() (request *ListMemoriesRequest) {
	request = &ListMemoriesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListMemories")
	return
}

func NewListMemoriesResponse() (response *ListMemoriesResponse) {
	response = &ListMemoriesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListMemories(request *ListMemoriesRequest) string {
	return c.ListMemoriesWithContext(context.Background(), request)
}

func (c *Client) ListMemoriesSend(request *ListMemoriesRequest) (*ListMemoriesResponse, error) {
	statusCode, msg, err := c.ListMemoriesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListMemoriesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListMemoriesWithContext(ctx context.Context, request *ListMemoriesRequest) string {
	if request == nil {
		request = NewListMemoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemoriesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListMemoriesWithContextV2(ctx context.Context, request *ListMemoriesRequest) (int, string, error) {
	if request == nil {
		request = NewListMemoriesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemories")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemoriesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryAgenticMemoryRequest() (request *QueryAgenticMemoryRequest) {
	request = &QueryAgenticMemoryRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemory")
	return
}

func NewQueryAgenticMemoryResponse() (response *QueryAgenticMemoryResponse) {
	response = &QueryAgenticMemoryResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryAgenticMemory(request *QueryAgenticMemoryRequest) string {
	return c.QueryAgenticMemoryWithContext(context.Background(), request)
}

func (c *Client) QueryAgenticMemorySend(request *QueryAgenticMemoryRequest) (*QueryAgenticMemoryResponse, error) {
	statusCode, msg, err := c.QueryAgenticMemoryWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryAgenticMemoryResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryAgenticMemoryWithContext(ctx context.Context, request *QueryAgenticMemoryRequest) string {
	if request == nil {
		request = NewQueryAgenticMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryAgenticMemoryResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryAgenticMemoryWithContextV2(ctx context.Context, request *QueryAgenticMemoryRequest) (int, string, error) {
	if request == nil {
		request = NewQueryAgenticMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryAgenticMemoryResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteMemoryRequest() (request *DeleteMemoryRequest) {
	request = &DeleteMemoryRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemory")
	return
}

func NewDeleteMemoryResponse() (response *DeleteMemoryResponse) {
	response = &DeleteMemoryResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteMemory(request *DeleteMemoryRequest) string {
	return c.DeleteMemoryWithContext(context.Background(), request)
}

func (c *Client) DeleteMemorySend(request *DeleteMemoryRequest) (*DeleteMemoryResponse, error) {
	statusCode, msg, err := c.DeleteMemoryWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteMemoryResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteMemoryWithContext(ctx context.Context, request *DeleteMemoryRequest) string {
	if request == nil {
		request = NewDeleteMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMemoryResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteMemoryWithContextV2(ctx context.Context, request *DeleteMemoryRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMemoryResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateMemoryRequest() (request *UpdateMemoryRequest) {
	request = &UpdateMemoryRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemory")
	return
}

func NewUpdateMemoryResponse() (response *UpdateMemoryResponse) {
	response = &UpdateMemoryResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateMemory(request *UpdateMemoryRequest) string {
	return c.UpdateMemoryWithContext(context.Background(), request)
}

func (c *Client) UpdateMemorySend(request *UpdateMemoryRequest) (*UpdateMemoryResponse, error) {
	statusCode, msg, err := c.UpdateMemoryWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateMemoryResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateMemoryWithContext(ctx context.Context, request *UpdateMemoryRequest) string {
	if request == nil {
		request = NewUpdateMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMemoryResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateMemoryWithContextV2(ctx context.Context, request *UpdateMemoryRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateMemoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMemory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMemoryResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryMemoryHistoryRequest() (request *QueryMemoryHistoryRequest) {
	request = &QueryMemoryHistoryRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryHistory")
	return
}

func NewQueryMemoryHistoryResponse() (response *QueryMemoryHistoryResponse) {
	response = &QueryMemoryHistoryResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryMemoryHistory(request *QueryMemoryHistoryRequest) string {
	return c.QueryMemoryHistoryWithContext(context.Background(), request)
}

func (c *Client) QueryMemoryHistorySend(request *QueryMemoryHistoryRequest) (*QueryMemoryHistoryResponse, error) {
	statusCode, msg, err := c.QueryMemoryHistoryWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryMemoryHistoryResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryMemoryHistoryWithContext(ctx context.Context, request *QueryMemoryHistoryRequest) string {
	if request == nil {
		request = NewQueryMemoryHistoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryHistory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryHistoryResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryMemoryHistoryWithContextV2(ctx context.Context, request *QueryMemoryHistoryRequest) (int, string, error) {
	if request == nil {
		request = NewQueryMemoryHistoryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryMemoryHistory")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryMemoryHistoryResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListTopicsRequest() (request *ListTopicsRequest) {
	request = &ListTopicsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListTopics")
	return
}

func NewListTopicsResponse() (response *ListTopicsResponse) {
	response = &ListTopicsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListTopics(request *ListTopicsRequest) string {
	return c.ListTopicsWithContext(context.Background(), request)
}

func (c *Client) ListTopicsSend(request *ListTopicsRequest) (*ListTopicsResponse, error) {
	statusCode, msg, err := c.ListTopicsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListTopicsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListTopicsWithContext(ctx context.Context, request *ListTopicsRequest) string {
	if request == nil {
		request = NewListTopicsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListTopics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListTopicsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListTopicsWithContextV2(ctx context.Context, request *ListTopicsRequest) (int, string, error) {
	if request == nil {
		request = NewListTopicsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListTopics")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListTopicsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateDocumentMetadataRequest() (request *UpdateDocumentMetadataRequest) {
	request = &UpdateDocumentMetadataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateDocumentMetadata")
	return
}

func NewUpdateDocumentMetadataResponse() (response *UpdateDocumentMetadataResponse) {
	response = &UpdateDocumentMetadataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateDocumentMetadata(request *UpdateDocumentMetadataRequest) string {
	return c.UpdateDocumentMetadataWithContext(context.Background(), request)
}

func (c *Client) UpdateDocumentMetadataSend(request *UpdateDocumentMetadataRequest) (*UpdateDocumentMetadataResponse, error) {
	statusCode, msg, err := c.UpdateDocumentMetadataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateDocumentMetadataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateDocumentMetadataWithContext(ctx context.Context, request *UpdateDocumentMetadataRequest) string {
	if request == nil {
		request = NewUpdateDocumentMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateDocumentMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateDocumentMetadataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateDocumentMetadataWithContextV2(ctx context.Context, request *UpdateDocumentMetadataRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateDocumentMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateDocumentMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateDocumentMetadataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteMetadataRequest() (request *DeleteMetadataRequest) {
	request = &DeleteMetadataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteMetadata")
	return
}

func NewDeleteMetadataResponse() (response *DeleteMetadataResponse) {
	response = &DeleteMetadataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteMetadata(request *DeleteMetadataRequest) string {
	return c.DeleteMetadataWithContext(context.Background(), request)
}

func (c *Client) DeleteMetadataSend(request *DeleteMetadataRequest) (*DeleteMetadataResponse, error) {
	statusCode, msg, err := c.DeleteMetadataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteMetadataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteMetadataWithContext(ctx context.Context, request *DeleteMetadataRequest) string {
	if request == nil {
		request = NewDeleteMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMetadataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteMetadataWithContextV2(ctx context.Context, request *DeleteMetadataRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteMetadataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateMetadataRequest() (request *UpdateMetadataRequest) {
	request = &UpdateMetadataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateMetadata")
	return
}

func NewUpdateMetadataResponse() (response *UpdateMetadataResponse) {
	response = &UpdateMetadataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateMetadata(request *UpdateMetadataRequest) string {
	return c.UpdateMetadataWithContext(context.Background(), request)
}

func (c *Client) UpdateMetadataSend(request *UpdateMetadataRequest) (*UpdateMetadataResponse, error) {
	statusCode, msg, err := c.UpdateMetadataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateMetadataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateMetadataWithContext(ctx context.Context, request *UpdateMetadataRequest) string {
	if request == nil {
		request = NewUpdateMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMetadataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateMetadataWithContextV2(ctx context.Context, request *UpdateMetadataRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateMetadataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateMetadataRequest() (request *CreateMetadataRequest) {
	request = &CreateMetadataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateMetadata")
	return
}

func NewCreateMetadataResponse() (response *CreateMetadataResponse) {
	response = &CreateMetadataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateMetadata(request *CreateMetadataRequest) string {
	return c.CreateMetadataWithContext(context.Background(), request)
}

func (c *Client) CreateMetadataSend(request *CreateMetadataRequest) (*CreateMetadataResponse, error) {
	statusCode, msg, err := c.CreateMetadataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateMetadataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateMetadataWithContext(ctx context.Context, request *CreateMetadataRequest) string {
	if request == nil {
		request = NewCreateMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMetadataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateMetadataWithContextV2(ctx context.Context, request *CreateMetadataRequest) (int, string, error) {
	if request == nil {
		request = NewCreateMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateMetadataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMetadataRequest() (request *DescribeMetadataRequest) {
	request = &DescribeMetadataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMetadata")
	return
}

func NewDescribeMetadataResponse() (response *DescribeMetadataResponse) {
	response = &DescribeMetadataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMetadata(request *DescribeMetadataRequest) string {
	return c.DescribeMetadataWithContext(context.Background(), request)
}

func (c *Client) DescribeMetadataSend(request *DescribeMetadataRequest) (*DescribeMetadataResponse, error) {
	statusCode, msg, err := c.DescribeMetadataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMetadataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMetadataWithContext(ctx context.Context, request *DescribeMetadataRequest) string {
	if request == nil {
		request = NewDescribeMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMetadataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMetadataWithContextV2(ctx context.Context, request *DescribeMetadataRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMetadataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMetadata")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMetadataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryAgenticMemoryStreamRequest() (request *QueryAgenticMemoryStreamRequest) {
	request = &QueryAgenticMemoryStreamRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemoryStream")
	return
}

func NewQueryAgenticMemoryStreamResponse() (response *QueryAgenticMemoryStreamResponse) {
	response = &QueryAgenticMemoryStreamResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryAgenticMemoryStream(request *QueryAgenticMemoryStreamRequest) string {
	return c.QueryAgenticMemoryStreamWithContext(context.Background(), request)
}

func (c *Client) QueryAgenticMemoryStreamSend(request *QueryAgenticMemoryStreamRequest) (*QueryAgenticMemoryStreamResponse, error) {
	statusCode, msg, err := c.QueryAgenticMemoryStreamWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryAgenticMemoryStreamResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryAgenticMemoryStreamWithContext(ctx context.Context, request *QueryAgenticMemoryStreamRequest) string {
	if request == nil {
		request = NewQueryAgenticMemoryStreamRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemoryStream")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryAgenticMemoryStreamResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryAgenticMemoryStreamWithContextV2(ctx context.Context, request *QueryAgenticMemoryStreamRequest) (int, string, error) {
	if request == nil {
		request = NewQueryAgenticMemoryStreamRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemoryStream")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewQueryAgenticMemoryStreamResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}

// QueryAgenticMemoryStreamStream consumes SSE events in real time. Returning an error
// from onEvent or cancelling ctx closes the connection.
func (c *Client) QueryAgenticMemoryStreamStream(ctx context.Context, request *QueryAgenticMemoryStreamRequest, onEvent func([]byte) error) error {
	if request == nil {
		request = NewQueryAgenticMemoryStreamRequest()
	}
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryAgenticMemoryStream")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")
	return c.SendStream(request, onEvent)
}
func NewDescribeStructuredDataRequest() (request *DescribeStructuredDataRequest) {
	request = &DescribeStructuredDataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeStructuredData")
	return
}

func NewDescribeStructuredDataResponse() (response *DescribeStructuredDataResponse) {
	response = &DescribeStructuredDataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeStructuredData(request *DescribeStructuredDataRequest) string {
	return c.DescribeStructuredDataWithContext(context.Background(), request)
}

func (c *Client) DescribeStructuredDataSend(request *DescribeStructuredDataRequest) (*DescribeStructuredDataResponse, error) {
	statusCode, msg, err := c.DescribeStructuredDataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeStructuredDataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeStructuredDataWithContext(ctx context.Context, request *DescribeStructuredDataRequest) string {
	if request == nil {
		request = NewDescribeStructuredDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeStructuredData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeStructuredDataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeStructuredDataWithContextV2(ctx context.Context, request *DescribeStructuredDataRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeStructuredDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeStructuredData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeStructuredDataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewBatchModifyStructuredDataRequest() (request *BatchModifyStructuredDataRequest) {
	request = &BatchModifyStructuredDataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyStructuredData")
	return
}

func NewBatchModifyStructuredDataResponse() (response *BatchModifyStructuredDataResponse) {
	response = &BatchModifyStructuredDataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) BatchModifyStructuredData(request *BatchModifyStructuredDataRequest) string {
	return c.BatchModifyStructuredDataWithContext(context.Background(), request)
}

func (c *Client) BatchModifyStructuredDataSend(request *BatchModifyStructuredDataRequest) (*BatchModifyStructuredDataResponse, error) {
	statusCode, msg, err := c.BatchModifyStructuredDataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct BatchModifyStructuredDataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) BatchModifyStructuredDataWithContext(ctx context.Context, request *BatchModifyStructuredDataRequest) string {
	if request == nil {
		request = NewBatchModifyStructuredDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyStructuredData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchModifyStructuredDataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) BatchModifyStructuredDataWithContextV2(ctx context.Context, request *BatchModifyStructuredDataRequest) (int, string, error) {
	if request == nil {
		request = NewBatchModifyStructuredDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyStructuredData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchModifyStructuredDataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemorySummaryStatsRequest() (request *DescribeMemorySummaryStatsRequest) {
	request = &DescribeMemorySummaryStatsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryStats")
	return
}

func NewDescribeMemorySummaryStatsResponse() (response *DescribeMemorySummaryStatsResponse) {
	response = &DescribeMemorySummaryStatsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemorySummaryStats(request *DescribeMemorySummaryStatsRequest) string {
	return c.DescribeMemorySummaryStatsWithContext(context.Background(), request)
}

func (c *Client) DescribeMemorySummaryStatsSend(request *DescribeMemorySummaryStatsRequest) (*DescribeMemorySummaryStatsResponse, error) {
	statusCode, msg, err := c.DescribeMemorySummaryStatsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemorySummaryStatsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemorySummaryStatsWithContext(ctx context.Context, request *DescribeMemorySummaryStatsRequest) string {
	if request == nil {
		request = NewDescribeMemorySummaryStatsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryStats")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryStatsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemorySummaryStatsWithContextV2(ctx context.Context, request *DescribeMemorySummaryStatsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemorySummaryStatsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryStats")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryStatsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListMemorySummaryUsersRequest() (request *ListMemorySummaryUsersRequest) {
	request = &ListMemorySummaryUsersRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListMemorySummaryUsers")
	return
}

func NewListMemorySummaryUsersResponse() (response *ListMemorySummaryUsersResponse) {
	response = &ListMemorySummaryUsersResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListMemorySummaryUsers(request *ListMemorySummaryUsersRequest) string {
	return c.ListMemorySummaryUsersWithContext(context.Background(), request)
}

func (c *Client) ListMemorySummaryUsersSend(request *ListMemorySummaryUsersRequest) (*ListMemorySummaryUsersResponse, error) {
	statusCode, msg, err := c.ListMemorySummaryUsersWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListMemorySummaryUsersResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListMemorySummaryUsersWithContext(ctx context.Context, request *ListMemorySummaryUsersRequest) string {
	if request == nil {
		request = NewListMemorySummaryUsersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemorySummaryUsers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemorySummaryUsersResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListMemorySummaryUsersWithContextV2(ctx context.Context, request *ListMemorySummaryUsersRequest) (int, string, error) {
	if request == nil {
		request = NewListMemorySummaryUsersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListMemorySummaryUsers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListMemorySummaryUsersResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemorySummaryArtifactFieldsRequest() (request *DescribeMemorySummaryArtifactFieldsRequest) {
	request = &DescribeMemorySummaryArtifactFieldsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifactFields")
	return
}

func NewDescribeMemorySummaryArtifactFieldsResponse() (response *DescribeMemorySummaryArtifactFieldsResponse) {
	response = &DescribeMemorySummaryArtifactFieldsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemorySummaryArtifactFields(request *DescribeMemorySummaryArtifactFieldsRequest) string {
	return c.DescribeMemorySummaryArtifactFieldsWithContext(context.Background(), request)
}

func (c *Client) DescribeMemorySummaryArtifactFieldsSend(request *DescribeMemorySummaryArtifactFieldsRequest) (*DescribeMemorySummaryArtifactFieldsResponse, error) {
	statusCode, msg, err := c.DescribeMemorySummaryArtifactFieldsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemorySummaryArtifactFieldsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemorySummaryArtifactFieldsWithContext(ctx context.Context, request *DescribeMemorySummaryArtifactFieldsRequest) string {
	if request == nil {
		request = NewDescribeMemorySummaryArtifactFieldsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifactFields")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryArtifactFieldsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemorySummaryArtifactFieldsWithContextV2(ctx context.Context, request *DescribeMemorySummaryArtifactFieldsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemorySummaryArtifactFieldsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifactFields")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryArtifactFieldsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemorySummaryArtifactsRequest() (request *DescribeMemorySummaryArtifactsRequest) {
	request = &DescribeMemorySummaryArtifactsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifacts")
	return
}

func NewDescribeMemorySummaryArtifactsResponse() (response *DescribeMemorySummaryArtifactsResponse) {
	response = &DescribeMemorySummaryArtifactsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemorySummaryArtifacts(request *DescribeMemorySummaryArtifactsRequest) string {
	return c.DescribeMemorySummaryArtifactsWithContext(context.Background(), request)
}

func (c *Client) DescribeMemorySummaryArtifactsSend(request *DescribeMemorySummaryArtifactsRequest) (*DescribeMemorySummaryArtifactsResponse, error) {
	statusCode, msg, err := c.DescribeMemorySummaryArtifactsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemorySummaryArtifactsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemorySummaryArtifactsWithContext(ctx context.Context, request *DescribeMemorySummaryArtifactsRequest) string {
	if request == nil {
		request = NewDescribeMemorySummaryArtifactsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifacts")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryArtifactsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemorySummaryArtifactsWithContextV2(ctx context.Context, request *DescribeMemorySummaryArtifactsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemorySummaryArtifactsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummaryArtifacts")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryArtifactsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeMemorySummaryRequest() (request *DescribeMemorySummaryRequest) {
	request = &DescribeMemorySummaryRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummary")
	return
}

func NewDescribeMemorySummaryResponse() (response *DescribeMemorySummaryResponse) {
	response = &DescribeMemorySummaryResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeMemorySummary(request *DescribeMemorySummaryRequest) string {
	return c.DescribeMemorySummaryWithContext(context.Background(), request)
}

func (c *Client) DescribeMemorySummarySend(request *DescribeMemorySummaryRequest) (*DescribeMemorySummaryResponse, error) {
	statusCode, msg, err := c.DescribeMemorySummaryWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeMemorySummaryResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeMemorySummaryWithContext(ctx context.Context, request *DescribeMemorySummaryRequest) string {
	if request == nil {
		request = NewDescribeMemorySummaryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummary")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeMemorySummaryWithContextV2(ctx context.Context, request *DescribeMemorySummaryRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeMemorySummaryRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeMemorySummary")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeMemorySummaryResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewImportKcbaseDocumentsRequest() (request *ImportKcbaseDocumentsRequest) {
	request = &ImportKcbaseDocumentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ImportKcbaseDocuments")
	return
}

func NewImportKcbaseDocumentsResponse() (response *ImportKcbaseDocumentsResponse) {
	response = &ImportKcbaseDocumentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ImportKcbaseDocuments(request *ImportKcbaseDocumentsRequest) string {
	return c.ImportKcbaseDocumentsWithContext(context.Background(), request)
}

func (c *Client) ImportKcbaseDocumentsSend(request *ImportKcbaseDocumentsRequest) (*ImportKcbaseDocumentsResponse, error) {
	statusCode, msg, err := c.ImportKcbaseDocumentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ImportKcbaseDocumentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ImportKcbaseDocumentsWithContext(ctx context.Context, request *ImportKcbaseDocumentsRequest) string {
	if request == nil {
		request = NewImportKcbaseDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ImportKcbaseDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewImportKcbaseDocumentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ImportKcbaseDocumentsWithContextV2(ctx context.Context, request *ImportKcbaseDocumentsRequest) (int, string, error) {
	if request == nil {
		request = NewImportKcbaseDocumentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ImportKcbaseDocuments")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewImportKcbaseDocumentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
