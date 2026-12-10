package v20260401

import (
	"context"
	"fmt"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common"
	ksyunhttp "github.com/kingsoftcloud/sdk-go/v2/ksyun/common/http"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common/profile"
)

const APIVersion = "2026-04-01"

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

func NewCreateSandboxTemplateRequest() (request *CreateSandboxTemplateRequest) {
	request = &CreateSandboxTemplateRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxTemplate")
	return
}

func NewCreateSandboxTemplateResponse() (response *CreateSandboxTemplateResponse) {
	response = &CreateSandboxTemplateResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSandboxTemplate(request *CreateSandboxTemplateRequest) string {
	return c.CreateSandboxTemplateWithContext(context.Background(), request)
}

func (c *Client) CreateSandboxTemplateSend(request *CreateSandboxTemplateRequest) (*CreateSandboxTemplateResponse, error) {
	statusCode, msg, err := c.CreateSandboxTemplateWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSandboxTemplateResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSandboxTemplateWithContext(ctx context.Context, request *CreateSandboxTemplateRequest) string {
	if request == nil {
		request = NewCreateSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxTemplateResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSandboxTemplateWithContextV2(ctx context.Context, request *CreateSandboxTemplateRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxTemplateResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateSandboxTemplateRequest() (request *UpdateSandboxTemplateRequest) {
	request = &UpdateSandboxTemplateRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxTemplate")
	return
}

func NewUpdateSandboxTemplateResponse() (response *UpdateSandboxTemplateResponse) {
	response = &UpdateSandboxTemplateResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateSandboxTemplate(request *UpdateSandboxTemplateRequest) string {
	return c.UpdateSandboxTemplateWithContext(context.Background(), request)
}

func (c *Client) UpdateSandboxTemplateSend(request *UpdateSandboxTemplateRequest) (*UpdateSandboxTemplateResponse, error) {
	statusCode, msg, err := c.UpdateSandboxTemplateWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateSandboxTemplateResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateSandboxTemplateWithContext(ctx context.Context, request *UpdateSandboxTemplateRequest) string {
	if request == nil {
		request = NewUpdateSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSandboxTemplateResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateSandboxTemplateWithContextV2(ctx context.Context, request *UpdateSandboxTemplateRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSandboxTemplateResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSandboxInstanceRequest() (request *DeleteSandboxInstanceRequest) {
	request = &DeleteSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxInstance")
	return
}

func NewDeleteSandboxInstanceResponse() (response *DeleteSandboxInstanceResponse) {
	response = &DeleteSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSandboxInstance(request *DeleteSandboxInstanceRequest) string {
	return c.DeleteSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) DeleteSandboxInstanceSend(request *DeleteSandboxInstanceRequest) (*DeleteSandboxInstanceResponse, error) {
	statusCode, msg, err := c.DeleteSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSandboxInstanceWithContext(ctx context.Context, request *DeleteSandboxInstanceRequest) string {
	if request == nil {
		request = NewDeleteSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSandboxInstanceWithContextV2(ctx context.Context, request *DeleteSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSandboxInstanceRequest() (request *GetSandboxInstanceRequest) {
	request = &GetSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstance")
	return
}

func NewGetSandboxInstanceResponse() (response *GetSandboxInstanceResponse) {
	response = &GetSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSandboxInstance(request *GetSandboxInstanceRequest) string {
	return c.GetSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) GetSandboxInstanceSend(request *GetSandboxInstanceRequest) (*GetSandboxInstanceResponse, error) {
	statusCode, msg, err := c.GetSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSandboxInstanceWithContext(ctx context.Context, request *GetSandboxInstanceRequest) string {
	if request == nil {
		request = NewGetSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSandboxInstanceWithContextV2(ctx context.Context, request *GetSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewGetSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSandboxInstanceListRequest() (request *GetSandboxInstanceListRequest) {
	request = &GetSandboxInstanceListRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceList")
	return
}

func NewGetSandboxInstanceListResponse() (response *GetSandboxInstanceListResponse) {
	response = &GetSandboxInstanceListResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSandboxInstanceList(request *GetSandboxInstanceListRequest) string {
	return c.GetSandboxInstanceListWithContext(context.Background(), request)
}

func (c *Client) GetSandboxInstanceListSend(request *GetSandboxInstanceListRequest) (*GetSandboxInstanceListResponse, error) {
	statusCode, msg, err := c.GetSandboxInstanceListWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSandboxInstanceListResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSandboxInstanceListWithContext(ctx context.Context, request *GetSandboxInstanceListRequest) string {
	if request == nil {
		request = NewGetSandboxInstanceListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxInstanceListResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSandboxInstanceListWithContextV2(ctx context.Context, request *GetSandboxInstanceListRequest) (int, string, error) {
	if request == nil {
		request = NewGetSandboxInstanceListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxInstanceListResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSandboxTemplateListRequest() (request *GetSandboxTemplateListRequest) {
	request = &GetSandboxTemplateListRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplateList")
	return
}

func NewGetSandboxTemplateListResponse() (response *GetSandboxTemplateListResponse) {
	response = &GetSandboxTemplateListResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSandboxTemplateList(request *GetSandboxTemplateListRequest) string {
	return c.GetSandboxTemplateListWithContext(context.Background(), request)
}

func (c *Client) GetSandboxTemplateListSend(request *GetSandboxTemplateListRequest) (*GetSandboxTemplateListResponse, error) {
	statusCode, msg, err := c.GetSandboxTemplateListWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSandboxTemplateListResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSandboxTemplateListWithContext(ctx context.Context, request *GetSandboxTemplateListRequest) string {
	if request == nil {
		request = NewGetSandboxTemplateListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplateList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxTemplateListResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSandboxTemplateListWithContextV2(ctx context.Context, request *GetSandboxTemplateListRequest) (int, string, error) {
	if request == nil {
		request = NewGetSandboxTemplateListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplateList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxTemplateListResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartSandboxInstanceRequest() (request *StartSandboxInstanceRequest) {
	request = &StartSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstance")
	return
}

func NewStartSandboxInstanceResponse() (response *StartSandboxInstanceResponse) {
	response = &StartSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartSandboxInstance(request *StartSandboxInstanceRequest) string {
	return c.StartSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) StartSandboxInstanceSend(request *StartSandboxInstanceRequest) (*StartSandboxInstanceResponse, error) {
	statusCode, msg, err := c.StartSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartSandboxInstanceWithContext(ctx context.Context, request *StartSandboxInstanceRequest) string {
	if request == nil {
		request = NewStartSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartSandboxInstanceWithContextV2(ctx context.Context, request *StartSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewStartSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSandboxTemplateRequest() (request *DeleteSandboxTemplateRequest) {
	request = &DeleteSandboxTemplateRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxTemplate")
	return
}

func NewDeleteSandboxTemplateResponse() (response *DeleteSandboxTemplateResponse) {
	response = &DeleteSandboxTemplateResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSandboxTemplate(request *DeleteSandboxTemplateRequest) string {
	return c.DeleteSandboxTemplateWithContext(context.Background(), request)
}

func (c *Client) DeleteSandboxTemplateSend(request *DeleteSandboxTemplateRequest) (*DeleteSandboxTemplateResponse, error) {
	statusCode, msg, err := c.DeleteSandboxTemplateWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSandboxTemplateResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSandboxTemplateWithContext(ctx context.Context, request *DeleteSandboxTemplateRequest) string {
	if request == nil {
		request = NewDeleteSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSandboxTemplateResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSandboxTemplateWithContextV2(ctx context.Context, request *DeleteSandboxTemplateRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSandboxTemplateResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSandboxTemplateRequest() (request *GetSandboxTemplateRequest) {
	request = &GetSandboxTemplateRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplate")
	return
}

func NewGetSandboxTemplateResponse() (response *GetSandboxTemplateResponse) {
	response = &GetSandboxTemplateResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSandboxTemplate(request *GetSandboxTemplateRequest) string {
	return c.GetSandboxTemplateWithContext(context.Background(), request)
}

func (c *Client) GetSandboxTemplateSend(request *GetSandboxTemplateRequest) (*GetSandboxTemplateResponse, error) {
	statusCode, msg, err := c.GetSandboxTemplateWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSandboxTemplateResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSandboxTemplateWithContext(ctx context.Context, request *GetSandboxTemplateRequest) string {
	if request == nil {
		request = NewGetSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxTemplateResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSandboxTemplateWithContextV2(ctx context.Context, request *GetSandboxTemplateRequest) (int, string, error) {
	if request == nil {
		request = NewGetSandboxTemplateRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxTemplate")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSandboxTemplateResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetPublicImageListRequest() (request *GetPublicImageListRequest) {
	request = &GetPublicImageListRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetPublicImageList")
	return
}

func NewGetPublicImageListResponse() (response *GetPublicImageListResponse) {
	response = &GetPublicImageListResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetPublicImageList(request *GetPublicImageListRequest) string {
	return c.GetPublicImageListWithContext(context.Background(), request)
}

func (c *Client) GetPublicImageListSend(request *GetPublicImageListRequest) (*GetPublicImageListResponse, error) {
	statusCode, msg, err := c.GetPublicImageListWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetPublicImageListResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetPublicImageListWithContext(ctx context.Context, request *GetPublicImageListRequest) string {
	if request == nil {
		request = NewGetPublicImageListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetPublicImageList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetPublicImageListResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetPublicImageListWithContextV2(ctx context.Context, request *GetPublicImageListRequest) (int, string, error) {
	if request == nil {
		request = NewGetPublicImageListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetPublicImageList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetPublicImageListResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateSandboxInstanceRequest() (request *UpdateSandboxInstanceRequest) {
	request = &UpdateSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxInstance")
	return
}

func NewUpdateSandboxInstanceResponse() (response *UpdateSandboxInstanceResponse) {
	response = &UpdateSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateSandboxInstance(request *UpdateSandboxInstanceRequest) string {
	return c.UpdateSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) UpdateSandboxInstanceSend(request *UpdateSandboxInstanceRequest) (*UpdateSandboxInstanceResponse, error) {
	statusCode, msg, err := c.UpdateSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateSandboxInstanceWithContext(ctx context.Context, request *UpdateSandboxInstanceRequest) string {
	if request == nil {
		request = NewUpdateSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewUpdateSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateSandboxInstanceWithContextV2(ctx context.Context, request *UpdateSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewUpdateSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateImageCacheRequest() (request *CreateImageCacheRequest) {
	request = &CreateImageCacheRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateImageCache")
	return
}

func NewCreateImageCacheResponse() (response *CreateImageCacheResponse) {
	response = &CreateImageCacheResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateImageCache(request *CreateImageCacheRequest) string {
	return c.CreateImageCacheWithContext(context.Background(), request)
}

func (c *Client) CreateImageCacheSend(request *CreateImageCacheRequest) (*CreateImageCacheResponse, error) {
	statusCode, msg, err := c.CreateImageCacheWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateImageCacheResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateImageCacheWithContext(ctx context.Context, request *CreateImageCacheRequest) string {
	if request == nil {
		request = NewCreateImageCacheRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateImageCache")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateImageCacheResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateImageCacheWithContextV2(ctx context.Context, request *CreateImageCacheRequest) (int, string, error) {
	if request == nil {
		request = NewCreateImageCacheRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateImageCache")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateImageCacheResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetImageCacheListRequest() (request *GetImageCacheListRequest) {
	request = &GetImageCacheListRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetImageCacheList")
	return
}

func NewGetImageCacheListResponse() (response *GetImageCacheListResponse) {
	response = &GetImageCacheListResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetImageCacheList(request *GetImageCacheListRequest) string {
	return c.GetImageCacheListWithContext(context.Background(), request)
}

func (c *Client) GetImageCacheListSend(request *GetImageCacheListRequest) (*GetImageCacheListResponse, error) {
	statusCode, msg, err := c.GetImageCacheListWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetImageCacheListResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetImageCacheListWithContext(ctx context.Context, request *GetImageCacheListRequest) string {
	if request == nil {
		request = NewGetImageCacheListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetImageCacheList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetImageCacheListResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetImageCacheListWithContextV2(ctx context.Context, request *GetImageCacheListRequest) (int, string, error) {
	if request == nil {
		request = NewGetImageCacheListRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetImageCacheList")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetImageCacheListResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteImageCacheRequest() (request *DeleteImageCacheRequest) {
	request = &DeleteImageCacheRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteImageCache")
	return
}

func NewDeleteImageCacheResponse() (response *DeleteImageCacheResponse) {
	response = &DeleteImageCacheResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteImageCache(request *DeleteImageCacheRequest) string {
	return c.DeleteImageCacheWithContext(context.Background(), request)
}

func (c *Client) DeleteImageCacheSend(request *DeleteImageCacheRequest) (*DeleteImageCacheResponse, error) {
	statusCode, msg, err := c.DeleteImageCacheWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteImageCacheResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteImageCacheWithContext(ctx context.Context, request *DeleteImageCacheRequest) string {
	if request == nil {
		request = NewDeleteImageCacheRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteImageCache")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteImageCacheResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteImageCacheWithContextV2(ctx context.Context, request *DeleteImageCacheRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteImageCacheRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteImageCache")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteImageCacheResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSandboxSnapshotRequest() (request *CreateSandboxSnapshotRequest) {
	request = &CreateSandboxSnapshotRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxSnapshot")
	return
}

func NewCreateSandboxSnapshotResponse() (response *CreateSandboxSnapshotResponse) {
	response = &CreateSandboxSnapshotResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSandboxSnapshot(request *CreateSandboxSnapshotRequest) string {
	return c.CreateSandboxSnapshotWithContext(context.Background(), request)
}

func (c *Client) CreateSandboxSnapshotSend(request *CreateSandboxSnapshotRequest) (*CreateSandboxSnapshotResponse, error) {
	statusCode, msg, err := c.CreateSandboxSnapshotWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSandboxSnapshotResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSandboxSnapshotWithContext(ctx context.Context, request *CreateSandboxSnapshotRequest) string {
	if request == nil {
		request = NewCreateSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxSnapshotResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSandboxSnapshotWithContextV2(ctx context.Context, request *CreateSandboxSnapshotRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxSnapshotResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSandboxSnapshotRequest() (request *DeleteSandboxSnapshotRequest) {
	request = &DeleteSandboxSnapshotRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxSnapshot")
	return
}

func NewDeleteSandboxSnapshotResponse() (response *DeleteSandboxSnapshotResponse) {
	response = &DeleteSandboxSnapshotResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSandboxSnapshot(request *DeleteSandboxSnapshotRequest) string {
	return c.DeleteSandboxSnapshotWithContext(context.Background(), request)
}

func (c *Client) DeleteSandboxSnapshotSend(request *DeleteSandboxSnapshotRequest) (*DeleteSandboxSnapshotResponse, error) {
	statusCode, msg, err := c.DeleteSandboxSnapshotWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSandboxSnapshotResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSandboxSnapshotWithContext(ctx context.Context, request *DeleteSandboxSnapshotRequest) string {
	if request == nil {
		request = NewDeleteSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSandboxSnapshotResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSandboxSnapshotWithContextV2(ctx context.Context, request *DeleteSandboxSnapshotRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSandboxSnapshotResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateSandboxSnapshotRequest() (request *UpdateSandboxSnapshotRequest) {
	request = &UpdateSandboxSnapshotRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxSnapshot")
	return
}

func NewUpdateSandboxSnapshotResponse() (response *UpdateSandboxSnapshotResponse) {
	response = &UpdateSandboxSnapshotResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateSandboxSnapshot(request *UpdateSandboxSnapshotRequest) string {
	return c.UpdateSandboxSnapshotWithContext(context.Background(), request)
}

func (c *Client) UpdateSandboxSnapshotSend(request *UpdateSandboxSnapshotRequest) (*UpdateSandboxSnapshotResponse, error) {
	statusCode, msg, err := c.UpdateSandboxSnapshotWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateSandboxSnapshotResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateSandboxSnapshotWithContext(ctx context.Context, request *UpdateSandboxSnapshotRequest) string {
	if request == nil {
		request = NewUpdateSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSandboxSnapshotResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateSandboxSnapshotWithContextV2(ctx context.Context, request *UpdateSandboxSnapshotRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateSandboxSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSandboxSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSandboxSnapshotResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSnapshotSourceInstanceRequest() (request *GetSnapshotSourceInstanceRequest) {
	request = &GetSnapshotSourceInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSnapshotSourceInstance")
	return
}

func NewGetSnapshotSourceInstanceResponse() (response *GetSnapshotSourceInstanceResponse) {
	response = &GetSnapshotSourceInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSnapshotSourceInstance(request *GetSnapshotSourceInstanceRequest) string {
	return c.GetSnapshotSourceInstanceWithContext(context.Background(), request)
}

func (c *Client) GetSnapshotSourceInstanceSend(request *GetSnapshotSourceInstanceRequest) (*GetSnapshotSourceInstanceResponse, error) {
	statusCode, msg, err := c.GetSnapshotSourceInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSnapshotSourceInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSnapshotSourceInstanceWithContext(ctx context.Context, request *GetSnapshotSourceInstanceRequest) string {
	if request == nil {
		request = NewGetSnapshotSourceInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSnapshotSourceInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSnapshotSourceInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSnapshotSourceInstanceWithContextV2(ctx context.Context, request *GetSnapshotSourceInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewGetSnapshotSourceInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSnapshotSourceInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSnapshotSourceInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartSandboxInstanceSnapshotRequest() (request *StartSandboxInstanceSnapshotRequest) {
	request = &StartSandboxInstanceSnapshotRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstanceSnapshot")
	return
}

func NewStartSandboxInstanceSnapshotResponse() (response *StartSandboxInstanceSnapshotResponse) {
	response = &StartSandboxInstanceSnapshotResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartSandboxInstanceSnapshot(request *StartSandboxInstanceSnapshotRequest) string {
	return c.StartSandboxInstanceSnapshotWithContext(context.Background(), request)
}

func (c *Client) StartSandboxInstanceSnapshotSend(request *StartSandboxInstanceSnapshotRequest) (*StartSandboxInstanceSnapshotResponse, error) {
	statusCode, msg, err := c.StartSandboxInstanceSnapshotWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartSandboxInstanceSnapshotResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartSandboxInstanceSnapshotWithContext(ctx context.Context, request *StartSandboxInstanceSnapshotRequest) string {
	if request == nil {
		request = NewStartSandboxInstanceSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstanceSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartSandboxInstanceSnapshotResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartSandboxInstanceSnapshotWithContextV2(ctx context.Context, request *StartSandboxInstanceSnapshotRequest) (int, string, error) {
	if request == nil {
		request = NewStartSandboxInstanceSnapshotRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartSandboxInstanceSnapshot")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartSandboxInstanceSnapshotResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewPauseSandboxInstanceRequest() (request *PauseSandboxInstanceRequest) {
	request = &PauseSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "PauseSandboxInstance")
	return
}

func NewPauseSandboxInstanceResponse() (response *PauseSandboxInstanceResponse) {
	response = &PauseSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) PauseSandboxInstance(request *PauseSandboxInstanceRequest) string {
	return c.PauseSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) PauseSandboxInstanceSend(request *PauseSandboxInstanceRequest) (*PauseSandboxInstanceResponse, error) {
	statusCode, msg, err := c.PauseSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct PauseSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) PauseSandboxInstanceWithContext(ctx context.Context, request *PauseSandboxInstanceRequest) string {
	if request == nil {
		request = NewPauseSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "PauseSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewPauseSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) PauseSandboxInstanceWithContextV2(ctx context.Context, request *PauseSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewPauseSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "PauseSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewPauseSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewResumeSandboxInstanceRequest() (request *ResumeSandboxInstanceRequest) {
	request = &ResumeSandboxInstanceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ResumeSandboxInstance")
	return
}

func NewResumeSandboxInstanceResponse() (response *ResumeSandboxInstanceResponse) {
	response = &ResumeSandboxInstanceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ResumeSandboxInstance(request *ResumeSandboxInstanceRequest) string {
	return c.ResumeSandboxInstanceWithContext(context.Background(), request)
}

func (c *Client) ResumeSandboxInstanceSend(request *ResumeSandboxInstanceRequest) (*ResumeSandboxInstanceResponse, error) {
	statusCode, msg, err := c.ResumeSandboxInstanceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ResumeSandboxInstanceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ResumeSandboxInstanceWithContext(ctx context.Context, request *ResumeSandboxInstanceRequest) string {
	if request == nil {
		request = NewResumeSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ResumeSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewResumeSandboxInstanceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ResumeSandboxInstanceWithContextV2(ctx context.Context, request *ResumeSandboxInstanceRequest) (int, string, error) {
	if request == nil {
		request = NewResumeSandboxInstanceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ResumeSandboxInstance")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewResumeSandboxInstanceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSandboxInstanceCommitRequest() (request *CreateSandboxInstanceCommitRequest) {
	request = &CreateSandboxInstanceCommitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxInstanceCommit")
	return
}

func NewCreateSandboxInstanceCommitResponse() (response *CreateSandboxInstanceCommitResponse) {
	response = &CreateSandboxInstanceCommitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSandboxInstanceCommit(request *CreateSandboxInstanceCommitRequest) string {
	return c.CreateSandboxInstanceCommitWithContext(context.Background(), request)
}

func (c *Client) CreateSandboxInstanceCommitSend(request *CreateSandboxInstanceCommitRequest) (*CreateSandboxInstanceCommitResponse, error) {
	statusCode, msg, err := c.CreateSandboxInstanceCommitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSandboxInstanceCommitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSandboxInstanceCommitWithContext(ctx context.Context, request *CreateSandboxInstanceCommitRequest) string {
	if request == nil {
		request = NewCreateSandboxInstanceCommitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxInstanceCommit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxInstanceCommitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSandboxInstanceCommitWithContextV2(ctx context.Context, request *CreateSandboxInstanceCommitRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSandboxInstanceCommitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSandboxInstanceCommit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSandboxInstanceCommitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSandboxInstanceCommitRequest() (request *GetSandboxInstanceCommitRequest) {
	request = &GetSandboxInstanceCommitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceCommit")
	return
}

func NewGetSandboxInstanceCommitResponse() (response *GetSandboxInstanceCommitResponse) {
	response = &GetSandboxInstanceCommitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSandboxInstanceCommit(request *GetSandboxInstanceCommitRequest) string {
	return c.GetSandboxInstanceCommitWithContext(context.Background(), request)
}

func (c *Client) GetSandboxInstanceCommitSend(request *GetSandboxInstanceCommitRequest) (*GetSandboxInstanceCommitResponse, error) {
	statusCode, msg, err := c.GetSandboxInstanceCommitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSandboxInstanceCommitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSandboxInstanceCommitWithContext(ctx context.Context, request *GetSandboxInstanceCommitRequest) string {
	if request == nil {
		request = NewGetSandboxInstanceCommitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceCommit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetSandboxInstanceCommitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSandboxInstanceCommitWithContextV2(ctx context.Context, request *GetSandboxInstanceCommitRequest) (int, string, error) {
	if request == nil {
		request = NewGetSandboxInstanceCommitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSandboxInstanceCommit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetSandboxInstanceCommitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
