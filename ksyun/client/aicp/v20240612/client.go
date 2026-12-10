package v20240612

import (
	"context"
	"fmt"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common"
	ksyunhttp "github.com/kingsoftcloud/sdk-go/v2/ksyun/common/http"
	"github.com/kingsoftcloud/sdk-go/v2/ksyun/common/profile"
)

const APIVersion = "2024-06-12"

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

func NewCreateResourcePoolRequest() (request *CreateResourcePoolRequest) {
	request = &CreateResourcePoolRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateResourcePool")
	return
}

func NewCreateResourcePoolResponse() (response *CreateResourcePoolResponse) {
	response = &CreateResourcePoolResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateResourcePool(request *CreateResourcePoolRequest) string {
	return c.CreateResourcePoolWithContext(context.Background(), request)
}

func (c *Client) CreateResourcePoolSend(request *CreateResourcePoolRequest) (*CreateResourcePoolResponse, error) {
	statusCode, msg, err := c.CreateResourcePoolWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateResourcePoolResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateResourcePoolWithContext(ctx context.Context, request *CreateResourcePoolRequest) string {
	if request == nil {
		request = NewCreateResourcePoolRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateResourcePool")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateResourcePoolResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateResourcePoolWithContextV2(ctx context.Context, request *CreateResourcePoolRequest) (int, string, error) {
	if request == nil {
		request = NewCreateResourcePoolRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateResourcePool")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateResourcePoolResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateStorageConfigRequest() (request *CreateStorageConfigRequest) {
	request = &CreateStorageConfigRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateStorageConfig")
	return
}

func NewCreateStorageConfigResponse() (response *CreateStorageConfigResponse) {
	response = &CreateStorageConfigResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateStorageConfig(request *CreateStorageConfigRequest) string {
	return c.CreateStorageConfigWithContext(context.Background(), request)
}

func (c *Client) CreateStorageConfigSend(request *CreateStorageConfigRequest) (*CreateStorageConfigResponse, error) {
	statusCode, msg, err := c.CreateStorageConfigWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateStorageConfigResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateStorageConfigWithContext(ctx context.Context, request *CreateStorageConfigRequest) string {
	if request == nil {
		request = NewCreateStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateStorageConfigResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateStorageConfigWithContextV2(ctx context.Context, request *CreateStorageConfigRequest) (int, string, error) {
	if request == nil {
		request = NewCreateStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateStorageConfigResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyStorageConfigRequest() (request *ModifyStorageConfigRequest) {
	request = &ModifyStorageConfigRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfig")
	return
}

func NewModifyStorageConfigResponse() (response *ModifyStorageConfigResponse) {
	response = &ModifyStorageConfigResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyStorageConfig(request *ModifyStorageConfigRequest) string {
	return c.ModifyStorageConfigWithContext(context.Background(), request)
}

func (c *Client) ModifyStorageConfigSend(request *ModifyStorageConfigRequest) (*ModifyStorageConfigResponse, error) {
	statusCode, msg, err := c.ModifyStorageConfigWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyStorageConfigResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyStorageConfigWithContext(ctx context.Context, request *ModifyStorageConfigRequest) string {
	if request == nil {
		request = NewModifyStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyStorageConfigResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyStorageConfigWithContextV2(ctx context.Context, request *ModifyStorageConfigRequest) (int, string, error) {
	if request == nil {
		request = NewModifyStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyStorageConfigResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeStorageConfigsRequest() (request *DescribeStorageConfigsRequest) {
	request = &DescribeStorageConfigsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeStorageConfigs")
	return
}

func NewDescribeStorageConfigsResponse() (response *DescribeStorageConfigsResponse) {
	response = &DescribeStorageConfigsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeStorageConfigs(request *DescribeStorageConfigsRequest) string {
	return c.DescribeStorageConfigsWithContext(context.Background(), request)
}

func (c *Client) DescribeStorageConfigsSend(request *DescribeStorageConfigsRequest) (*DescribeStorageConfigsResponse, error) {
	statusCode, msg, err := c.DescribeStorageConfigsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeStorageConfigsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeStorageConfigsWithContext(ctx context.Context, request *DescribeStorageConfigsRequest) string {
	if request == nil {
		request = NewDescribeStorageConfigsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeStorageConfigs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeStorageConfigsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeStorageConfigsWithContextV2(ctx context.Context, request *DescribeStorageConfigsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeStorageConfigsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeStorageConfigs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeStorageConfigsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteStorageConfigRequest() (request *DeleteStorageConfigRequest) {
	request = &DeleteStorageConfigRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteStorageConfig")
	return
}

func NewDeleteStorageConfigResponse() (response *DeleteStorageConfigResponse) {
	response = &DeleteStorageConfigResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteStorageConfig(request *DeleteStorageConfigRequest) string {
	return c.DeleteStorageConfigWithContext(context.Background(), request)
}

func (c *Client) DeleteStorageConfigSend(request *DeleteStorageConfigRequest) (*DeleteStorageConfigResponse, error) {
	statusCode, msg, err := c.DeleteStorageConfigWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteStorageConfigResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteStorageConfigWithContext(ctx context.Context, request *DeleteStorageConfigRequest) string {
	if request == nil {
		request = NewDeleteStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteStorageConfigResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteStorageConfigWithContextV2(ctx context.Context, request *DeleteStorageConfigRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteStorageConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteStorageConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteStorageConfigResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewSaveNotebookImageRequest() (request *SaveNotebookImageRequest) {
	request = &SaveNotebookImageRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "SaveNotebookImage")
	return
}

func NewSaveNotebookImageResponse() (response *SaveNotebookImageResponse) {
	response = &SaveNotebookImageResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) SaveNotebookImage(request *SaveNotebookImageRequest) string {
	return c.SaveNotebookImageWithContext(context.Background(), request)
}

func (c *Client) SaveNotebookImageSend(request *SaveNotebookImageRequest) (*SaveNotebookImageResponse, error) {
	statusCode, msg, err := c.SaveNotebookImageWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct SaveNotebookImageResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) SaveNotebookImageWithContext(ctx context.Context, request *SaveNotebookImageRequest) string {
	if request == nil {
		request = NewSaveNotebookImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SaveNotebookImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewSaveNotebookImageResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) SaveNotebookImageWithContextV2(ctx context.Context, request *SaveNotebookImageRequest) (int, string, error) {
	if request == nil {
		request = NewSaveNotebookImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SaveNotebookImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewSaveNotebookImageResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyNotebookRequest() (request *ModifyNotebookRequest) {
	request = &ModifyNotebookRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyNotebook")
	return
}

func NewModifyNotebookResponse() (response *ModifyNotebookResponse) {
	response = &ModifyNotebookResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyNotebook(request *ModifyNotebookRequest) string {
	return c.ModifyNotebookWithContext(context.Background(), request)
}

func (c *Client) ModifyNotebookSend(request *ModifyNotebookRequest) (*ModifyNotebookResponse, error) {
	statusCode, msg, err := c.ModifyNotebookWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyNotebookResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyNotebookWithContext(ctx context.Context, request *ModifyNotebookRequest) string {
	if request == nil {
		request = NewModifyNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyNotebookResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyNotebookWithContextV2(ctx context.Context, request *ModifyNotebookRequest) (int, string, error) {
	if request == nil {
		request = NewModifyNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyNotebookResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteNotebookRequest() (request *DeleteNotebookRequest) {
	request = &DeleteNotebookRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteNotebook")
	return
}

func NewDeleteNotebookResponse() (response *DeleteNotebookResponse) {
	response = &DeleteNotebookResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteNotebook(request *DeleteNotebookRequest) string {
	return c.DeleteNotebookWithContext(context.Background(), request)
}

func (c *Client) DeleteNotebookSend(request *DeleteNotebookRequest) (*DeleteNotebookResponse, error) {
	statusCode, msg, err := c.DeleteNotebookWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteNotebookResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteNotebookWithContext(ctx context.Context, request *DeleteNotebookRequest) string {
	if request == nil {
		request = NewDeleteNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteNotebookResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteNotebookWithContextV2(ctx context.Context, request *DeleteNotebookRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteNotebookResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeNotebooksRequest() (request *DescribeNotebooksRequest) {
	request = &DescribeNotebooksRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebooks")
	return
}

func NewDescribeNotebooksResponse() (response *DescribeNotebooksResponse) {
	response = &DescribeNotebooksResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeNotebooks(request *DescribeNotebooksRequest) string {
	return c.DescribeNotebooksWithContext(context.Background(), request)
}

func (c *Client) DescribeNotebooksSend(request *DescribeNotebooksRequest) (*DescribeNotebooksResponse, error) {
	statusCode, msg, err := c.DescribeNotebooksWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeNotebooksResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeNotebooksWithContext(ctx context.Context, request *DescribeNotebooksRequest) string {
	if request == nil {
		request = NewDescribeNotebooksRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebooks")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebooksResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeNotebooksWithContextV2(ctx context.Context, request *DescribeNotebooksRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeNotebooksRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebooks")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebooksResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateNotebookRequest() (request *CreateNotebookRequest) {
	request = &CreateNotebookRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateNotebook")
	return
}

func NewCreateNotebookResponse() (response *CreateNotebookResponse) {
	response = &CreateNotebookResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateNotebook(request *CreateNotebookRequest) string {
	return c.CreateNotebookWithContext(context.Background(), request)
}

func (c *Client) CreateNotebookSend(request *CreateNotebookRequest) (*CreateNotebookResponse, error) {
	statusCode, msg, err := c.CreateNotebookWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateNotebookResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateNotebookWithContext(ctx context.Context, request *CreateNotebookRequest) string {
	if request == nil {
		request = NewCreateNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateNotebookResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateNotebookWithContextV2(ctx context.Context, request *CreateNotebookRequest) (int, string, error) {
	if request == nil {
		request = NewCreateNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateNotebookResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableKlogRequest() (request *EnableKlogRequest) {
	request = &EnableKlogRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableKlog")
	return
}

func NewEnableKlogResponse() (response *EnableKlogResponse) {
	response = &EnableKlogResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableKlog(request *EnableKlogRequest) string {
	return c.EnableKlogWithContext(context.Background(), request)
}

func (c *Client) EnableKlogSend(request *EnableKlogRequest) (*EnableKlogResponse, error) {
	statusCode, msg, err := c.EnableKlogWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableKlogResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableKlogWithContext(ctx context.Context, request *EnableKlogRequest) string {
	if request == nil {
		request = NewEnableKlogRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableKlog")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableKlogResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableKlogWithContextV2(ctx context.Context, request *EnableKlogRequest) (int, string, error) {
	if request == nil {
		request = NewEnableKlogRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableKlog")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableKlogResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateImageRequest() (request *CreateImageRequest) {
	request = &CreateImageRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateImage")
	return
}

func NewCreateImageResponse() (response *CreateImageResponse) {
	response = &CreateImageResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateImage(request *CreateImageRequest) string {
	return c.CreateImageWithContext(context.Background(), request)
}

func (c *Client) CreateImageSend(request *CreateImageRequest) (*CreateImageResponse, error) {
	statusCode, msg, err := c.CreateImageWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateImageResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateImageWithContext(ctx context.Context, request *CreateImageRequest) string {
	if request == nil {
		request = NewCreateImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateImageResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateImageWithContextV2(ctx context.Context, request *CreateImageRequest) (int, string, error) {
	if request == nil {
		request = NewCreateImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateImageResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteImageRequest() (request *DeleteImageRequest) {
	request = &DeleteImageRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteImage")
	return
}

func NewDeleteImageResponse() (response *DeleteImageResponse) {
	response = &DeleteImageResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteImage(request *DeleteImageRequest) string {
	return c.DeleteImageWithContext(context.Background(), request)
}

func (c *Client) DeleteImageSend(request *DeleteImageRequest) (*DeleteImageResponse, error) {
	statusCode, msg, err := c.DeleteImageWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteImageResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteImageWithContext(ctx context.Context, request *DeleteImageRequest) string {
	if request == nil {
		request = NewDeleteImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteImageResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteImageWithContextV2(ctx context.Context, request *DeleteImageRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteImageResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyImageRequest() (request *ModifyImageRequest) {
	request = &ModifyImageRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyImage")
	return
}

func NewModifyImageResponse() (response *ModifyImageResponse) {
	response = &ModifyImageResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyImage(request *ModifyImageRequest) string {
	return c.ModifyImageWithContext(context.Background(), request)
}

func (c *Client) ModifyImageSend(request *ModifyImageRequest) (*ModifyImageResponse, error) {
	statusCode, msg, err := c.ModifyImageWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyImageResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyImageWithContext(ctx context.Context, request *ModifyImageRequest) string {
	if request == nil {
		request = NewModifyImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewModifyImageResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyImageWithContextV2(ctx context.Context, request *ModifyImageRequest) (int, string, error) {
	if request == nil {
		request = NewModifyImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewModifyImageResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeImagesRequest() (request *DescribeImagesRequest) {
	request = &DescribeImagesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeImages")
	return
}

func NewDescribeImagesResponse() (response *DescribeImagesResponse) {
	response = &DescribeImagesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeImages(request *DescribeImagesRequest) string {
	return c.DescribeImagesWithContext(context.Background(), request)
}

func (c *Client) DescribeImagesSend(request *DescribeImagesRequest) (*DescribeImagesResponse, error) {
	statusCode, msg, err := c.DescribeImagesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeImagesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeImagesWithContext(ctx context.Context, request *DescribeImagesRequest) string {
	if request == nil {
		request = NewDescribeImagesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeImages")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeImagesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeImagesWithContextV2(ctx context.Context, request *DescribeImagesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeImagesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeImages")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeImagesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateInferenceRequest() (request *CreateInferenceRequest) {
	request = &CreateInferenceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateInference")
	return
}

func NewCreateInferenceResponse() (response *CreateInferenceResponse) {
	response = &CreateInferenceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateInference(request *CreateInferenceRequest) string {
	return c.CreateInferenceWithContext(context.Background(), request)
}

func (c *Client) CreateInferenceSend(request *CreateInferenceRequest) (*CreateInferenceResponse, error) {
	statusCode, msg, err := c.CreateInferenceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateInferenceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateInferenceWithContext(ctx context.Context, request *CreateInferenceRequest) string {
	if request == nil {
		request = NewCreateInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateInferenceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateInferenceWithContextV2(ctx context.Context, request *CreateInferenceRequest) (int, string, error) {
	if request == nil {
		request = NewCreateInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateInferenceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetInferenceModelsRequest() (request *GetInferenceModelsRequest) {
	request = &GetInferenceModelsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceModels")
	return
}

func NewGetInferenceModelsResponse() (response *GetInferenceModelsResponse) {
	response = &GetInferenceModelsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetInferenceModels(request *GetInferenceModelsRequest) string {
	return c.GetInferenceModelsWithContext(context.Background(), request)
}

func (c *Client) GetInferenceModelsSend(request *GetInferenceModelsRequest) (*GetInferenceModelsResponse, error) {
	statusCode, msg, err := c.GetInferenceModelsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetInferenceModelsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetInferenceModelsWithContext(ctx context.Context, request *GetInferenceModelsRequest) string {
	if request == nil {
		request = NewGetInferenceModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceModelsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetInferenceModelsWithContextV2(ctx context.Context, request *GetInferenceModelsRequest) (int, string, error) {
	if request == nil {
		request = NewGetInferenceModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceModelsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetInferenceLogsRequest() (request *GetInferenceLogsRequest) {
	request = &GetInferenceLogsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceLogs")
	return
}

func NewGetInferenceLogsResponse() (response *GetInferenceLogsResponse) {
	response = &GetInferenceLogsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetInferenceLogs(request *GetInferenceLogsRequest) string {
	return c.GetInferenceLogsWithContext(context.Background(), request)
}

func (c *Client) GetInferenceLogsSend(request *GetInferenceLogsRequest) (*GetInferenceLogsResponse, error) {
	statusCode, msg, err := c.GetInferenceLogsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetInferenceLogsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetInferenceLogsWithContext(ctx context.Context, request *GetInferenceLogsRequest) string {
	if request == nil {
		request = NewGetInferenceLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceLogsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetInferenceLogsWithContextV2(ctx context.Context, request *GetInferenceLogsRequest) (int, string, error) {
	if request == nil {
		request = NewGetInferenceLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceLogsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopNotebookRequest() (request *StopNotebookRequest) {
	request = &StopNotebookRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopNotebook")
	return
}

func NewStopNotebookResponse() (response *StopNotebookResponse) {
	response = &StopNotebookResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopNotebook(request *StopNotebookRequest) string {
	return c.StopNotebookWithContext(context.Background(), request)
}

func (c *Client) StopNotebookSend(request *StopNotebookRequest) (*StopNotebookResponse, error) {
	statusCode, msg, err := c.StopNotebookWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopNotebookResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopNotebookWithContext(ctx context.Context, request *StopNotebookRequest) string {
	if request == nil {
		request = NewStopNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopNotebookResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopNotebookWithContextV2(ctx context.Context, request *StopNotebookRequest) (int, string, error) {
	if request == nil {
		request = NewStopNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopNotebookResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartNotebookRequest() (request *StartNotebookRequest) {
	request = &StartNotebookRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartNotebook")
	return
}

func NewStartNotebookResponse() (response *StartNotebookResponse) {
	response = &StartNotebookResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartNotebook(request *StartNotebookRequest) string {
	return c.StartNotebookWithContext(context.Background(), request)
}

func (c *Client) StartNotebookSend(request *StartNotebookRequest) (*StartNotebookResponse, error) {
	statusCode, msg, err := c.StartNotebookWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartNotebookResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartNotebookWithContext(ctx context.Context, request *StartNotebookRequest) string {
	if request == nil {
		request = NewStartNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartNotebookResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartNotebookWithContextV2(ctx context.Context, request *StartNotebookRequest) (int, string, error) {
	if request == nil {
		request = NewStartNotebookRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartNotebook")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartNotebookResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetWebIdeUrlRequest() (request *GetWebIdeUrlRequest) {
	request = &GetWebIdeUrlRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetWebIdeUrl")
	return
}

func NewGetWebIdeUrlResponse() (response *GetWebIdeUrlResponse) {
	response = &GetWebIdeUrlResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetWebIdeUrl(request *GetWebIdeUrlRequest) string {
	return c.GetWebIdeUrlWithContext(context.Background(), request)
}

func (c *Client) GetWebIdeUrlSend(request *GetWebIdeUrlRequest) (*GetWebIdeUrlResponse, error) {
	statusCode, msg, err := c.GetWebIdeUrlWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetWebIdeUrlResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetWebIdeUrlWithContext(ctx context.Context, request *GetWebIdeUrlRequest) string {
	if request == nil {
		request = NewGetWebIdeUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetWebIdeUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetWebIdeUrlResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetWebIdeUrlWithContextV2(ctx context.Context, request *GetWebIdeUrlRequest) (int, string, error) {
	if request == nil {
		request = NewGetWebIdeUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetWebIdeUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetWebIdeUrlResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeNotebookEventsRequest() (request *DescribeNotebookEventsRequest) {
	request = &DescribeNotebookEventsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookEvents")
	return
}

func NewDescribeNotebookEventsResponse() (response *DescribeNotebookEventsResponse) {
	response = &DescribeNotebookEventsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeNotebookEvents(request *DescribeNotebookEventsRequest) string {
	return c.DescribeNotebookEventsWithContext(context.Background(), request)
}

func (c *Client) DescribeNotebookEventsSend(request *DescribeNotebookEventsRequest) (*DescribeNotebookEventsResponse, error) {
	statusCode, msg, err := c.DescribeNotebookEventsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeNotebookEventsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeNotebookEventsWithContext(ctx context.Context, request *DescribeNotebookEventsRequest) string {
	if request == nil {
		request = NewDescribeNotebookEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookEventsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeNotebookEventsWithContextV2(ctx context.Context, request *DescribeNotebookEventsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeNotebookEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookEventsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeNotebookLogRequest() (request *DescribeNotebookLogRequest) {
	request = &DescribeNotebookLogRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookLog")
	return
}

func NewDescribeNotebookLogResponse() (response *DescribeNotebookLogResponse) {
	response = &DescribeNotebookLogResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeNotebookLog(request *DescribeNotebookLogRequest) string {
	return c.DescribeNotebookLogWithContext(context.Background(), request)
}

func (c *Client) DescribeNotebookLogSend(request *DescribeNotebookLogRequest) (*DescribeNotebookLogResponse, error) {
	statusCode, msg, err := c.DescribeNotebookLogWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeNotebookLogResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeNotebookLogWithContext(ctx context.Context, request *DescribeNotebookLogRequest) string {
	if request == nil {
		request = NewDescribeNotebookLogRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookLog")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookLogResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeNotebookLogWithContextV2(ctx context.Context, request *DescribeNotebookLogRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeNotebookLogRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookLog")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookLogResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyComponentsRequest() (request *ModifyComponentsRequest) {
	request = &ModifyComponentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyComponents")
	return
}

func NewModifyComponentsResponse() (response *ModifyComponentsResponse) {
	response = &ModifyComponentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyComponents(request *ModifyComponentsRequest) string {
	return c.ModifyComponentsWithContext(context.Background(), request)
}

func (c *Client) ModifyComponentsSend(request *ModifyComponentsRequest) (*ModifyComponentsResponse, error) {
	statusCode, msg, err := c.ModifyComponentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyComponentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyComponentsWithContext(ctx context.Context, request *ModifyComponentsRequest) string {
	if request == nil {
		request = NewModifyComponentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyComponents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyComponentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyComponentsWithContextV2(ctx context.Context, request *ModifyComponentsRequest) (int, string, error) {
	if request == nil {
		request = NewModifyComponentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyComponents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyComponentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetInferenceAutoScaleStrategyRequest() (request *GetInferenceAutoScaleStrategyRequest) {
	request = &GetInferenceAutoScaleStrategyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceAutoScaleStrategy")
	return
}

func NewGetInferenceAutoScaleStrategyResponse() (response *GetInferenceAutoScaleStrategyResponse) {
	response = &GetInferenceAutoScaleStrategyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetInferenceAutoScaleStrategy(request *GetInferenceAutoScaleStrategyRequest) string {
	return c.GetInferenceAutoScaleStrategyWithContext(context.Background(), request)
}

func (c *Client) GetInferenceAutoScaleStrategySend(request *GetInferenceAutoScaleStrategyRequest) (*GetInferenceAutoScaleStrategyResponse, error) {
	statusCode, msg, err := c.GetInferenceAutoScaleStrategyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetInferenceAutoScaleStrategyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetInferenceAutoScaleStrategyWithContext(ctx context.Context, request *GetInferenceAutoScaleStrategyRequest) string {
	if request == nil {
		request = NewGetInferenceAutoScaleStrategyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceAutoScaleStrategy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceAutoScaleStrategyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetInferenceAutoScaleStrategyWithContextV2(ctx context.Context, request *GetInferenceAutoScaleStrategyRequest) (int, string, error) {
	if request == nil {
		request = NewGetInferenceAutoScaleStrategyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceAutoScaleStrategy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceAutoScaleStrategyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyTerminatePolicyRequest() (request *ModifyTerminatePolicyRequest) {
	request = &ModifyTerminatePolicyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyTerminatePolicy")
	return
}

func NewModifyTerminatePolicyResponse() (response *ModifyTerminatePolicyResponse) {
	response = &ModifyTerminatePolicyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyTerminatePolicy(request *ModifyTerminatePolicyRequest) string {
	return c.ModifyTerminatePolicyWithContext(context.Background(), request)
}

func (c *Client) ModifyTerminatePolicySend(request *ModifyTerminatePolicyRequest) (*ModifyTerminatePolicyResponse, error) {
	statusCode, msg, err := c.ModifyTerminatePolicyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyTerminatePolicyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyTerminatePolicyWithContext(ctx context.Context, request *ModifyTerminatePolicyRequest) string {
	if request == nil {
		request = NewModifyTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyTerminatePolicyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyTerminatePolicyWithContextV2(ctx context.Context, request *ModifyTerminatePolicyRequest) (int, string, error) {
	if request == nil {
		request = NewModifyTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyTerminatePolicyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTerminatePolicyRequest() (request *DescribeTerminatePolicyRequest) {
	request = &DescribeTerminatePolicyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminatePolicy")
	return
}

func NewDescribeTerminatePolicyResponse() (response *DescribeTerminatePolicyResponse) {
	response = &DescribeTerminatePolicyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTerminatePolicy(request *DescribeTerminatePolicyRequest) string {
	return c.DescribeTerminatePolicyWithContext(context.Background(), request)
}

func (c *Client) DescribeTerminatePolicySend(request *DescribeTerminatePolicyRequest) (*DescribeTerminatePolicyResponse, error) {
	statusCode, msg, err := c.DescribeTerminatePolicyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTerminatePolicyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTerminatePolicyWithContext(ctx context.Context, request *DescribeTerminatePolicyRequest) string {
	if request == nil {
		request = NewDescribeTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTerminatePolicyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTerminatePolicyWithContextV2(ctx context.Context, request *DescribeTerminatePolicyRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTerminatePolicyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateTerminatePolicyRequest() (request *CreateTerminatePolicyRequest) {
	request = &CreateTerminatePolicyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateTerminatePolicy")
	return
}

func NewCreateTerminatePolicyResponse() (response *CreateTerminatePolicyResponse) {
	response = &CreateTerminatePolicyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateTerminatePolicy(request *CreateTerminatePolicyRequest) string {
	return c.CreateTerminatePolicyWithContext(context.Background(), request)
}

func (c *Client) CreateTerminatePolicySend(request *CreateTerminatePolicyRequest) (*CreateTerminatePolicyResponse, error) {
	statusCode, msg, err := c.CreateTerminatePolicyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateTerminatePolicyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateTerminatePolicyWithContext(ctx context.Context, request *CreateTerminatePolicyRequest) string {
	if request == nil {
		request = NewCreateTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateTerminatePolicyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateTerminatePolicyWithContextV2(ctx context.Context, request *CreateTerminatePolicyRequest) (int, string, error) {
	if request == nil {
		request = NewCreateTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateTerminatePolicyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteTerminatePolicyRequest() (request *DeleteTerminatePolicyRequest) {
	request = &DeleteTerminatePolicyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteTerminatePolicy")
	return
}

func NewDeleteTerminatePolicyResponse() (response *DeleteTerminatePolicyResponse) {
	response = &DeleteTerminatePolicyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteTerminatePolicy(request *DeleteTerminatePolicyRequest) string {
	return c.DeleteTerminatePolicyWithContext(context.Background(), request)
}

func (c *Client) DeleteTerminatePolicySend(request *DeleteTerminatePolicyRequest) (*DeleteTerminatePolicyResponse, error) {
	statusCode, msg, err := c.DeleteTerminatePolicyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteTerminatePolicyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteTerminatePolicyWithContext(ctx context.Context, request *DeleteTerminatePolicyRequest) string {
	if request == nil {
		request = NewDeleteTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteTerminatePolicyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteTerminatePolicyWithContextV2(ctx context.Context, request *DeleteTerminatePolicyRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteTerminatePolicyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteTerminatePolicy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteTerminatePolicyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopNotebookSavingImageRequest() (request *StopNotebookSavingImageRequest) {
	request = &StopNotebookSavingImageRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopNotebookSavingImage")
	return
}

func NewStopNotebookSavingImageResponse() (response *StopNotebookSavingImageResponse) {
	response = &StopNotebookSavingImageResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopNotebookSavingImage(request *StopNotebookSavingImageRequest) string {
	return c.StopNotebookSavingImageWithContext(context.Background(), request)
}

func (c *Client) StopNotebookSavingImageSend(request *StopNotebookSavingImageRequest) (*StopNotebookSavingImageResponse, error) {
	statusCode, msg, err := c.StopNotebookSavingImageWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopNotebookSavingImageResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopNotebookSavingImageWithContext(ctx context.Context, request *StopNotebookSavingImageRequest) string {
	if request == nil {
		request = NewStopNotebookSavingImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopNotebookSavingImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopNotebookSavingImageResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopNotebookSavingImageWithContextV2(ctx context.Context, request *StopNotebookSavingImageRequest) (int, string, error) {
	if request == nil {
		request = NewStopNotebookSavingImageRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopNotebookSavingImage")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopNotebookSavingImageResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableApikeyStatusRequest() (request *EnableApikeyStatusRequest) {
	request = &EnableApikeyStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableApikeyStatus")
	return
}

func NewEnableApikeyStatusResponse() (response *EnableApikeyStatusResponse) {
	response = &EnableApikeyStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableApikeyStatus(request *EnableApikeyStatusRequest) string {
	return c.EnableApikeyStatusWithContext(context.Background(), request)
}

func (c *Client) EnableApikeyStatusSend(request *EnableApikeyStatusRequest) (*EnableApikeyStatusResponse, error) {
	statusCode, msg, err := c.EnableApikeyStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableApikeyStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableApikeyStatusWithContext(ctx context.Context, request *EnableApikeyStatusRequest) string {
	if request == nil {
		request = NewEnableApikeyStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableApikeyStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableApikeyStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableApikeyStatusWithContextV2(ctx context.Context, request *EnableApikeyStatusRequest) (int, string, error) {
	if request == nil {
		request = NewEnableApikeyStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableApikeyStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableApikeyStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyApikeyRequest() (request *ModifyApikeyRequest) {
	request = &ModifyApikeyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyApikey")
	return
}

func NewModifyApikeyResponse() (response *ModifyApikeyResponse) {
	response = &ModifyApikeyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyApikey(request *ModifyApikeyRequest) string {
	return c.ModifyApikeyWithContext(context.Background(), request)
}

func (c *Client) ModifyApikeySend(request *ModifyApikeyRequest) (*ModifyApikeyResponse, error) {
	statusCode, msg, err := c.ModifyApikeyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyApikeyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyApikeyWithContext(ctx context.Context, request *ModifyApikeyRequest) string {
	if request == nil {
		request = NewModifyApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyApikeyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyApikeyWithContextV2(ctx context.Context, request *ModifyApikeyRequest) (int, string, error) {
	if request == nil {
		request = NewModifyApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyApikeyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewActivateApiServiceRequest() (request *ActivateApiServiceRequest) {
	request = &ActivateApiServiceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ActivateApiService")
	return
}

func NewActivateApiServiceResponse() (response *ActivateApiServiceResponse) {
	response = &ActivateApiServiceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ActivateApiService(request *ActivateApiServiceRequest) string {
	return c.ActivateApiServiceWithContext(context.Background(), request)
}

func (c *Client) ActivateApiServiceSend(request *ActivateApiServiceRequest) (*ActivateApiServiceResponse, error) {
	statusCode, msg, err := c.ActivateApiServiceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ActivateApiServiceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ActivateApiServiceWithContext(ctx context.Context, request *ActivateApiServiceRequest) string {
	if request == nil {
		request = NewActivateApiServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateApiService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateApiServiceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ActivateApiServiceWithContextV2(ctx context.Context, request *ActivateApiServiceRequest) (int, string, error) {
	if request == nil {
		request = NewActivateApiServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ActivateApiService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewActivateApiServiceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteApikeyRequest() (request *DeleteApikeyRequest) {
	request = &DeleteApikeyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteApikey")
	return
}

func NewDeleteApikeyResponse() (response *DeleteApikeyResponse) {
	response = &DeleteApikeyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteApikey(request *DeleteApikeyRequest) string {
	return c.DeleteApikeyWithContext(context.Background(), request)
}

func (c *Client) DeleteApikeySend(request *DeleteApikeyRequest) (*DeleteApikeyResponse, error) {
	statusCode, msg, err := c.DeleteApikeyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteApikeyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteApikeyWithContext(ctx context.Context, request *DeleteApikeyRequest) string {
	if request == nil {
		request = NewDeleteApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteApikeyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteApikeyWithContextV2(ctx context.Context, request *DeleteApikeyRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteApikeyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeModelsRequest() (request *DescribeModelsRequest) {
	request = &DescribeModelsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeModels")
	return
}

func NewDescribeModelsResponse() (response *DescribeModelsResponse) {
	response = &DescribeModelsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeModels(request *DescribeModelsRequest) string {
	return c.DescribeModelsWithContext(context.Background(), request)
}

func (c *Client) DescribeModelsSend(request *DescribeModelsRequest) (*DescribeModelsResponse, error) {
	statusCode, msg, err := c.DescribeModelsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeModelsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeModelsWithContext(ctx context.Context, request *DescribeModelsRequest) string {
	if request == nil {
		request = NewDescribeModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeModelsWithContextV2(ctx context.Context, request *DescribeModelsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateApikeyRequest() (request *CreateApikeyRequest) {
	request = &CreateApikeyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateApikey")
	return
}

func NewCreateApikeyResponse() (response *CreateApikeyResponse) {
	response = &CreateApikeyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateApikey(request *CreateApikeyRequest) string {
	return c.CreateApikeyWithContext(context.Background(), request)
}

func (c *Client) CreateApikeySend(request *CreateApikeyRequest) (*CreateApikeyResponse, error) {
	statusCode, msg, err := c.CreateApikeyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateApikeyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateApikeyWithContext(ctx context.Context, request *CreateApikeyRequest) string {
	if request == nil {
		request = NewCreateApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateApikeyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateApikeyWithContextV2(ctx context.Context, request *CreateApikeyRequest) (int, string, error) {
	if request == nil {
		request = NewCreateApikeyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateApikey")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateApikeyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetModelDetailRequest() (request *GetModelDetailRequest) {
	request = &GetModelDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetModelDetail")
	return
}

func NewGetModelDetailResponse() (response *GetModelDetailResponse) {
	response = &GetModelDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetModelDetail(request *GetModelDetailRequest) string {
	return c.GetModelDetailWithContext(context.Background(), request)
}

func (c *Client) GetModelDetailSend(request *GetModelDetailRequest) (*GetModelDetailResponse, error) {
	statusCode, msg, err := c.GetModelDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetModelDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetModelDetailWithContext(ctx context.Context, request *GetModelDetailRequest) string {
	if request == nil {
		request = NewGetModelDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetModelDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetModelDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetModelDetailWithContextV2(ctx context.Context, request *GetModelDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetModelDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetModelDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetModelDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeApikeysRequest() (request *DescribeApikeysRequest) {
	request = &DescribeApikeysRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeApikeys")
	return
}

func NewDescribeApikeysResponse() (response *DescribeApikeysResponse) {
	response = &DescribeApikeysResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeApikeys(request *DescribeApikeysRequest) string {
	return c.DescribeApikeysWithContext(context.Background(), request)
}

func (c *Client) DescribeApikeysSend(request *DescribeApikeysRequest) (*DescribeApikeysResponse, error) {
	statusCode, msg, err := c.DescribeApikeysWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeApikeysResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeApikeysWithContext(ctx context.Context, request *DescribeApikeysRequest) string {
	if request == nil {
		request = NewDescribeApikeysRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeApikeys")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeApikeysResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeApikeysWithContextV2(ctx context.Context, request *DescribeApikeysRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeApikeysRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeApikeys")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeApikeysResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewQueryTokenDataRequest() (request *QueryTokenDataRequest) {
	request = &QueryTokenDataRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "QueryTokenData")
	return
}

func NewQueryTokenDataResponse() (response *QueryTokenDataResponse) {
	response = &QueryTokenDataResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) QueryTokenData(request *QueryTokenDataRequest) string {
	return c.QueryTokenDataWithContext(context.Background(), request)
}

func (c *Client) QueryTokenDataSend(request *QueryTokenDataRequest) (*QueryTokenDataResponse, error) {
	statusCode, msg, err := c.QueryTokenDataWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct QueryTokenDataResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) QueryTokenDataWithContext(ctx context.Context, request *QueryTokenDataRequest) string {
	if request == nil {
		request = NewQueryTokenDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryTokenData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewQueryTokenDataResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) QueryTokenDataWithContextV2(ctx context.Context, request *QueryTokenDataRequest) (int, string, error) {
	if request == nil {
		request = NewQueryTokenDataRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "QueryTokenData")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewQueryTokenDataResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetApiServiceRequest() (request *GetApiServiceRequest) {
	request = &GetApiServiceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetApiService")
	return
}

func NewGetApiServiceResponse() (response *GetApiServiceResponse) {
	response = &GetApiServiceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetApiService(request *GetApiServiceRequest) string {
	return c.GetApiServiceWithContext(context.Background(), request)
}

func (c *Client) GetApiServiceSend(request *GetApiServiceRequest) (*GetApiServiceResponse, error) {
	statusCode, msg, err := c.GetApiServiceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetApiServiceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetApiServiceWithContext(ctx context.Context, request *GetApiServiceRequest) string {
	if request == nil {
		request = NewGetApiServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiServiceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetApiServiceWithContextV2(ctx context.Context, request *GetApiServiceRequest) (int, string, error) {
	if request == nil {
		request = NewGetApiServiceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetApiService")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetApiServiceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetBatchInferenceJobsFinalResultDownloadUrlRequest() (request *GetBatchInferenceJobsFinalResultDownloadUrlRequest) {
	request = &GetBatchInferenceJobsFinalResultDownloadUrlRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetBatchInferenceJobsFinalResultDownloadUrl")
	return
}

func NewGetBatchInferenceJobsFinalResultDownloadUrlResponse() (response *GetBatchInferenceJobsFinalResultDownloadUrlResponse) {
	response = &GetBatchInferenceJobsFinalResultDownloadUrlResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetBatchInferenceJobsFinalResultDownloadUrl(request *GetBatchInferenceJobsFinalResultDownloadUrlRequest) string {
	return c.GetBatchInferenceJobsFinalResultDownloadUrlWithContext(context.Background(), request)
}

func (c *Client) GetBatchInferenceJobsFinalResultDownloadUrlSend(request *GetBatchInferenceJobsFinalResultDownloadUrlRequest) (*GetBatchInferenceJobsFinalResultDownloadUrlResponse, error) {
	statusCode, msg, err := c.GetBatchInferenceJobsFinalResultDownloadUrlWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetBatchInferenceJobsFinalResultDownloadUrlResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetBatchInferenceJobsFinalResultDownloadUrlWithContext(ctx context.Context, request *GetBatchInferenceJobsFinalResultDownloadUrlRequest) string {
	if request == nil {
		request = NewGetBatchInferenceJobsFinalResultDownloadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetBatchInferenceJobsFinalResultDownloadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetBatchInferenceJobsFinalResultDownloadUrlResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetBatchInferenceJobsFinalResultDownloadUrlWithContextV2(ctx context.Context, request *GetBatchInferenceJobsFinalResultDownloadUrlRequest) (int, string, error) {
	if request == nil {
		request = NewGetBatchInferenceJobsFinalResultDownloadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetBatchInferenceJobsFinalResultDownloadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetBatchInferenceJobsFinalResultDownloadUrlResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeInferenceJobsKs3AuthInfoRequest() (request *DescribeInferenceJobsKs3AuthInfoRequest) {
	request = &DescribeInferenceJobsKs3AuthInfoRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceJobsKs3AuthInfo")
	return
}

func NewDescribeInferenceJobsKs3AuthInfoResponse() (response *DescribeInferenceJobsKs3AuthInfoResponse) {
	response = &DescribeInferenceJobsKs3AuthInfoResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeInferenceJobsKs3AuthInfo(request *DescribeInferenceJobsKs3AuthInfoRequest) string {
	return c.DescribeInferenceJobsKs3AuthInfoWithContext(context.Background(), request)
}

func (c *Client) DescribeInferenceJobsKs3AuthInfoSend(request *DescribeInferenceJobsKs3AuthInfoRequest) (*DescribeInferenceJobsKs3AuthInfoResponse, error) {
	statusCode, msg, err := c.DescribeInferenceJobsKs3AuthInfoWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeInferenceJobsKs3AuthInfoResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeInferenceJobsKs3AuthInfoWithContext(ctx context.Context, request *DescribeInferenceJobsKs3AuthInfoRequest) string {
	if request == nil {
		request = NewDescribeInferenceJobsKs3AuthInfoRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceJobsKs3AuthInfo")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferenceJobsKs3AuthInfoResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeInferenceJobsKs3AuthInfoWithContextV2(ctx context.Context, request *DescribeInferenceJobsKs3AuthInfoRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeInferenceJobsKs3AuthInfoRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceJobsKs3AuthInfo")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferenceJobsKs3AuthInfoResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopBatchInferenceJobRequest() (request *StopBatchInferenceJobRequest) {
	request = &StopBatchInferenceJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopBatchInferenceJob")
	return
}

func NewStopBatchInferenceJobResponse() (response *StopBatchInferenceJobResponse) {
	response = &StopBatchInferenceJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopBatchInferenceJob(request *StopBatchInferenceJobRequest) string {
	return c.StopBatchInferenceJobWithContext(context.Background(), request)
}

func (c *Client) StopBatchInferenceJobSend(request *StopBatchInferenceJobRequest) (*StopBatchInferenceJobResponse, error) {
	statusCode, msg, err := c.StopBatchInferenceJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopBatchInferenceJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopBatchInferenceJobWithContext(ctx context.Context, request *StopBatchInferenceJobRequest) string {
	if request == nil {
		request = NewStopBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStopBatchInferenceJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopBatchInferenceJobWithContextV2(ctx context.Context, request *StopBatchInferenceJobRequest) (int, string, error) {
	if request == nil {
		request = NewStopBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStopBatchInferenceJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateBatchInferenceJobRequest() (request *CreateBatchInferenceJobRequest) {
	request = &CreateBatchInferenceJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateBatchInferenceJob")
	return
}

func NewCreateBatchInferenceJobResponse() (response *CreateBatchInferenceJobResponse) {
	response = &CreateBatchInferenceJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateBatchInferenceJob(request *CreateBatchInferenceJobRequest) string {
	return c.CreateBatchInferenceJobWithContext(context.Background(), request)
}

func (c *Client) CreateBatchInferenceJobSend(request *CreateBatchInferenceJobRequest) (*CreateBatchInferenceJobResponse, error) {
	statusCode, msg, err := c.CreateBatchInferenceJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateBatchInferenceJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateBatchInferenceJobWithContext(ctx context.Context, request *CreateBatchInferenceJobRequest) string {
	if request == nil {
		request = NewCreateBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateBatchInferenceJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateBatchInferenceJobWithContextV2(ctx context.Context, request *CreateBatchInferenceJobRequest) (int, string, error) {
	if request == nil {
		request = NewCreateBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateBatchInferenceJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyBatchInferenceJobRequest() (request *ModifyBatchInferenceJobRequest) {
	request = &ModifyBatchInferenceJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyBatchInferenceJob")
	return
}

func NewModifyBatchInferenceJobResponse() (response *ModifyBatchInferenceJobResponse) {
	response = &ModifyBatchInferenceJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyBatchInferenceJob(request *ModifyBatchInferenceJobRequest) string {
	return c.ModifyBatchInferenceJobWithContext(context.Background(), request)
}

func (c *Client) ModifyBatchInferenceJobSend(request *ModifyBatchInferenceJobRequest) (*ModifyBatchInferenceJobResponse, error) {
	statusCode, msg, err := c.ModifyBatchInferenceJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyBatchInferenceJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyBatchInferenceJobWithContext(ctx context.Context, request *ModifyBatchInferenceJobRequest) string {
	if request == nil {
		request = NewModifyBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyBatchInferenceJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyBatchInferenceJobWithContextV2(ctx context.Context, request *ModifyBatchInferenceJobRequest) (int, string, error) {
	if request == nil {
		request = NewModifyBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyBatchInferenceJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeBatchInferenceJobsRequest() (request *DescribeBatchInferenceJobsRequest) {
	request = &DescribeBatchInferenceJobsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeBatchInferenceJobs")
	return
}

func NewDescribeBatchInferenceJobsResponse() (response *DescribeBatchInferenceJobsResponse) {
	response = &DescribeBatchInferenceJobsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeBatchInferenceJobs(request *DescribeBatchInferenceJobsRequest) string {
	return c.DescribeBatchInferenceJobsWithContext(context.Background(), request)
}

func (c *Client) DescribeBatchInferenceJobsSend(request *DescribeBatchInferenceJobsRequest) (*DescribeBatchInferenceJobsResponse, error) {
	statusCode, msg, err := c.DescribeBatchInferenceJobsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeBatchInferenceJobsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeBatchInferenceJobsWithContext(ctx context.Context, request *DescribeBatchInferenceJobsRequest) string {
	if request == nil {
		request = NewDescribeBatchInferenceJobsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeBatchInferenceJobs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeBatchInferenceJobsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeBatchInferenceJobsWithContextV2(ctx context.Context, request *DescribeBatchInferenceJobsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeBatchInferenceJobsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeBatchInferenceJobs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeBatchInferenceJobsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteBatchInferenceJobRequest() (request *DeleteBatchInferenceJobRequest) {
	request = &DeleteBatchInferenceJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteBatchInferenceJob")
	return
}

func NewDeleteBatchInferenceJobResponse() (response *DeleteBatchInferenceJobResponse) {
	response = &DeleteBatchInferenceJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteBatchInferenceJob(request *DeleteBatchInferenceJobRequest) string {
	return c.DeleteBatchInferenceJobWithContext(context.Background(), request)
}

func (c *Client) DeleteBatchInferenceJobSend(request *DeleteBatchInferenceJobRequest) (*DeleteBatchInferenceJobResponse, error) {
	statusCode, msg, err := c.DeleteBatchInferenceJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteBatchInferenceJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteBatchInferenceJobWithContext(ctx context.Context, request *DeleteBatchInferenceJobRequest) string {
	if request == nil {
		request = NewDeleteBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteBatchInferenceJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteBatchInferenceJobWithContextV2(ctx context.Context, request *DeleteBatchInferenceJobRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteBatchInferenceJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteBatchInferenceJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteBatchInferenceJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableModelsRequest() (request *EnableModelsRequest) {
	request = &EnableModelsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableModels")
	return
}

func NewEnableModelsResponse() (response *EnableModelsResponse) {
	response = &EnableModelsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableModels(request *EnableModelsRequest) string {
	return c.EnableModelsWithContext(context.Background(), request)
}

func (c *Client) EnableModelsSend(request *EnableModelsRequest) (*EnableModelsResponse, error) {
	statusCode, msg, err := c.EnableModelsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableModelsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableModelsWithContext(ctx context.Context, request *EnableModelsRequest) string {
	if request == nil {
		request = NewEnableModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableModelsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableModelsWithContextV2(ctx context.Context, request *EnableModelsRequest) (int, string, error) {
	if request == nil {
		request = NewEnableModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableModelsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeModelQuotasRequest() (request *DescribeModelQuotasRequest) {
	request = &DescribeModelQuotasRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelQuotas")
	return
}

func NewDescribeModelQuotasResponse() (response *DescribeModelQuotasResponse) {
	response = &DescribeModelQuotasResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeModelQuotas(request *DescribeModelQuotasRequest) string {
	return c.DescribeModelQuotasWithContext(context.Background(), request)
}

func (c *Client) DescribeModelQuotasSend(request *DescribeModelQuotasRequest) (*DescribeModelQuotasResponse, error) {
	statusCode, msg, err := c.DescribeModelQuotasWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeModelQuotasResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeModelQuotasWithContext(ctx context.Context, request *DescribeModelQuotasRequest) string {
	if request == nil {
		request = NewDescribeModelQuotasRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelQuotas")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelQuotasResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeModelQuotasWithContextV2(ctx context.Context, request *DescribeModelQuotasRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeModelQuotasRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelQuotas")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelQuotasResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDisableModelsRequest() (request *DisableModelsRequest) {
	request = &DisableModelsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DisableModels")
	return
}

func NewDisableModelsResponse() (response *DisableModelsResponse) {
	response = &DisableModelsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DisableModels(request *DisableModelsRequest) string {
	return c.DisableModelsWithContext(context.Background(), request)
}

func (c *Client) DisableModelsSend(request *DisableModelsRequest) (*DisableModelsResponse, error) {
	statusCode, msg, err := c.DisableModelsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DisableModelsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DisableModelsWithContext(ctx context.Context, request *DisableModelsRequest) string {
	if request == nil {
		request = NewDisableModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableModelsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DisableModelsWithContextV2(ctx context.Context, request *DisableModelsRequest) (int, string, error) {
	if request == nil {
		request = NewDisableModelsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableModels")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableModelsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableOverFreeLimitRequest() (request *EnableOverFreeLimitRequest) {
	request = &EnableOverFreeLimitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableOverFreeLimit")
	return
}

func NewEnableOverFreeLimitResponse() (response *EnableOverFreeLimitResponse) {
	response = &EnableOverFreeLimitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableOverFreeLimit(request *EnableOverFreeLimitRequest) string {
	return c.EnableOverFreeLimitWithContext(context.Background(), request)
}

func (c *Client) EnableOverFreeLimitSend(request *EnableOverFreeLimitRequest) (*EnableOverFreeLimitResponse, error) {
	statusCode, msg, err := c.EnableOverFreeLimitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableOverFreeLimitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableOverFreeLimitWithContext(ctx context.Context, request *EnableOverFreeLimitRequest) string {
	if request == nil {
		request = NewEnableOverFreeLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableOverFreeLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableOverFreeLimitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableOverFreeLimitWithContextV2(ctx context.Context, request *EnableOverFreeLimitRequest) (int, string, error) {
	if request == nil {
		request = NewEnableOverFreeLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableOverFreeLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableOverFreeLimitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTrainJobEventsRequest() (request *DescribeTrainJobEventsRequest) {
	request = &DescribeTrainJobEventsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobEvents")
	return
}

func NewDescribeTrainJobEventsResponse() (response *DescribeTrainJobEventsResponse) {
	response = &DescribeTrainJobEventsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTrainJobEvents(request *DescribeTrainJobEventsRequest) string {
	return c.DescribeTrainJobEventsWithContext(context.Background(), request)
}

func (c *Client) DescribeTrainJobEventsSend(request *DescribeTrainJobEventsRequest) (*DescribeTrainJobEventsResponse, error) {
	statusCode, msg, err := c.DescribeTrainJobEventsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTrainJobEventsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTrainJobEventsWithContext(ctx context.Context, request *DescribeTrainJobEventsRequest) string {
	if request == nil {
		request = NewDescribeTrainJobEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobEventsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTrainJobEventsWithContextV2(ctx context.Context, request *DescribeTrainJobEventsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTrainJobEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobEventsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopTrainJobRequest() (request *StopTrainJobRequest) {
	request = &StopTrainJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopTrainJob")
	return
}

func NewStopTrainJobResponse() (response *StopTrainJobResponse) {
	response = &StopTrainJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopTrainJob(request *StopTrainJobRequest) string {
	return c.StopTrainJobWithContext(context.Background(), request)
}

func (c *Client) StopTrainJobSend(request *StopTrainJobRequest) (*StopTrainJobResponse, error) {
	statusCode, msg, err := c.StopTrainJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopTrainJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopTrainJobWithContext(ctx context.Context, request *StopTrainJobRequest) string {
	if request == nil {
		request = NewStopTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopTrainJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopTrainJobWithContextV2(ctx context.Context, request *StopTrainJobRequest) (int, string, error) {
	if request == nil {
		request = NewStopTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopTrainJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartTrainJobRequest() (request *StartTrainJobRequest) {
	request = &StartTrainJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartTrainJob")
	return
}

func NewStartTrainJobResponse() (response *StartTrainJobResponse) {
	response = &StartTrainJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartTrainJob(request *StartTrainJobRequest) string {
	return c.StartTrainJobWithContext(context.Background(), request)
}

func (c *Client) StartTrainJobSend(request *StartTrainJobRequest) (*StartTrainJobResponse, error) {
	statusCode, msg, err := c.StartTrainJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartTrainJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartTrainJobWithContext(ctx context.Context, request *StartTrainJobRequest) string {
	if request == nil {
		request = NewStartTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartTrainJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartTrainJobWithContextV2(ctx context.Context, request *StartTrainJobRequest) (int, string, error) {
	if request == nil {
		request = NewStartTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartTrainJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteTrainJobRequest() (request *DeleteTrainJobRequest) {
	request = &DeleteTrainJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteTrainJob")
	return
}

func NewDeleteTrainJobResponse() (response *DeleteTrainJobResponse) {
	response = &DeleteTrainJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteTrainJob(request *DeleteTrainJobRequest) string {
	return c.DeleteTrainJobWithContext(context.Background(), request)
}

func (c *Client) DeleteTrainJobSend(request *DeleteTrainJobRequest) (*DeleteTrainJobResponse, error) {
	statusCode, msg, err := c.DeleteTrainJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteTrainJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteTrainJobWithContext(ctx context.Context, request *DeleteTrainJobRequest) string {
	if request == nil {
		request = NewDeleteTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteTrainJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteTrainJobWithContextV2(ctx context.Context, request *DeleteTrainJobRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteTrainJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyTrainJobRequest() (request *ModifyTrainJobRequest) {
	request = &ModifyTrainJobRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyTrainJob")
	return
}

func NewModifyTrainJobResponse() (response *ModifyTrainJobResponse) {
	response = &ModifyTrainJobResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyTrainJob(request *ModifyTrainJobRequest) string {
	return c.ModifyTrainJobWithContext(context.Background(), request)
}

func (c *Client) ModifyTrainJobSend(request *ModifyTrainJobRequest) (*ModifyTrainJobResponse, error) {
	statusCode, msg, err := c.ModifyTrainJobWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyTrainJobResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyTrainJobWithContext(ctx context.Context, request *ModifyTrainJobRequest) string {
	if request == nil {
		request = NewModifyTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyTrainJobResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyTrainJobWithContextV2(ctx context.Context, request *ModifyTrainJobRequest) (int, string, error) {
	if request == nil {
		request = NewModifyTrainJobRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyTrainJob")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyTrainJobResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTrainJobPodLogsRequest() (request *DescribeTrainJobPodLogsRequest) {
	request = &DescribeTrainJobPodLogsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPodLogs")
	return
}

func NewDescribeTrainJobPodLogsResponse() (response *DescribeTrainJobPodLogsResponse) {
	response = &DescribeTrainJobPodLogsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTrainJobPodLogs(request *DescribeTrainJobPodLogsRequest) string {
	return c.DescribeTrainJobPodLogsWithContext(context.Background(), request)
}

func (c *Client) DescribeTrainJobPodLogsSend(request *DescribeTrainJobPodLogsRequest) (*DescribeTrainJobPodLogsResponse, error) {
	statusCode, msg, err := c.DescribeTrainJobPodLogsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTrainJobPodLogsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTrainJobPodLogsWithContext(ctx context.Context, request *DescribeTrainJobPodLogsRequest) string {
	if request == nil {
		request = NewDescribeTrainJobPodLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPodLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobPodLogsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTrainJobPodLogsWithContextV2(ctx context.Context, request *DescribeTrainJobPodLogsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTrainJobPodLogsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPodLogs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobPodLogsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTrainJobPodsRequest() (request *DescribeTrainJobPodsRequest) {
	request = &DescribeTrainJobPodsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPods")
	return
}

func NewDescribeTrainJobPodsResponse() (response *DescribeTrainJobPodsResponse) {
	response = &DescribeTrainJobPodsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTrainJobPods(request *DescribeTrainJobPodsRequest) string {
	return c.DescribeTrainJobPodsWithContext(context.Background(), request)
}

func (c *Client) DescribeTrainJobPodsSend(request *DescribeTrainJobPodsRequest) (*DescribeTrainJobPodsResponse, error) {
	statusCode, msg, err := c.DescribeTrainJobPodsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTrainJobPodsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTrainJobPodsWithContext(ctx context.Context, request *DescribeTrainJobPodsRequest) string {
	if request == nil {
		request = NewDescribeTrainJobPodsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPods")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobPodsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTrainJobPodsWithContextV2(ctx context.Context, request *DescribeTrainJobPodsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTrainJobPodsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobPods")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobPodsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeInferencesRequest() (request *DescribeInferencesRequest) {
	request = &DescribeInferencesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferences")
	return
}

func NewDescribeInferencesResponse() (response *DescribeInferencesResponse) {
	response = &DescribeInferencesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeInferences(request *DescribeInferencesRequest) string {
	return c.DescribeInferencesWithContext(context.Background(), request)
}

func (c *Client) DescribeInferencesSend(request *DescribeInferencesRequest) (*DescribeInferencesResponse, error) {
	statusCode, msg, err := c.DescribeInferencesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeInferencesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeInferencesWithContext(ctx context.Context, request *DescribeInferencesRequest) string {
	if request == nil {
		request = NewDescribeInferencesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferences")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferencesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeInferencesWithContextV2(ctx context.Context, request *DescribeInferencesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeInferencesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferences")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferencesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewSetInferenceAutoScaleStrategyRequest() (request *SetInferenceAutoScaleStrategyRequest) {
	request = &SetInferenceAutoScaleStrategyRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceAutoScaleStrategy")
	return
}

func NewSetInferenceAutoScaleStrategyResponse() (response *SetInferenceAutoScaleStrategyResponse) {
	response = &SetInferenceAutoScaleStrategyResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) SetInferenceAutoScaleStrategy(request *SetInferenceAutoScaleStrategyRequest) string {
	return c.SetInferenceAutoScaleStrategyWithContext(context.Background(), request)
}

func (c *Client) SetInferenceAutoScaleStrategySend(request *SetInferenceAutoScaleStrategyRequest) (*SetInferenceAutoScaleStrategyResponse, error) {
	statusCode, msg, err := c.SetInferenceAutoScaleStrategyWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct SetInferenceAutoScaleStrategyResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) SetInferenceAutoScaleStrategyWithContext(ctx context.Context, request *SetInferenceAutoScaleStrategyRequest) string {
	if request == nil {
		request = NewSetInferenceAutoScaleStrategyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceAutoScaleStrategy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetInferenceAutoScaleStrategyResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) SetInferenceAutoScaleStrategyWithContextV2(ctx context.Context, request *SetInferenceAutoScaleStrategyRequest) (int, string, error) {
	if request == nil {
		request = NewSetInferenceAutoScaleStrategyRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceAutoScaleStrategy")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetInferenceAutoScaleStrategyResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteInferenceRequest() (request *DeleteInferenceRequest) {
	request = &DeleteInferenceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteInference")
	return
}

func NewDeleteInferenceResponse() (response *DeleteInferenceResponse) {
	response = &DeleteInferenceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteInference(request *DeleteInferenceRequest) string {
	return c.DeleteInferenceWithContext(context.Background(), request)
}

func (c *Client) DeleteInferenceSend(request *DeleteInferenceRequest) (*DeleteInferenceResponse, error) {
	statusCode, msg, err := c.DeleteInferenceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteInferenceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteInferenceWithContext(ctx context.Context, request *DeleteInferenceRequest) string {
	if request == nil {
		request = NewDeleteInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteInferenceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteInferenceWithContextV2(ctx context.Context, request *DeleteInferenceRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteInferenceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopInferenceRequest() (request *StopInferenceRequest) {
	request = &StopInferenceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopInference")
	return
}

func NewStopInferenceResponse() (response *StopInferenceResponse) {
	response = &StopInferenceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopInference(request *StopInferenceRequest) string {
	return c.StopInferenceWithContext(context.Background(), request)
}

func (c *Client) StopInferenceSend(request *StopInferenceRequest) (*StopInferenceResponse, error) {
	statusCode, msg, err := c.StopInferenceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopInferenceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopInferenceWithContext(ctx context.Context, request *StopInferenceRequest) string {
	if request == nil {
		request = NewStopInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopInferenceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopInferenceWithContextV2(ctx context.Context, request *StopInferenceRequest) (int, string, error) {
	if request == nil {
		request = NewStopInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStopInferenceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetInferenceDetailRequest() (request *GetInferenceDetailRequest) {
	request = &GetInferenceDetailRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceDetail")
	return
}

func NewGetInferenceDetailResponse() (response *GetInferenceDetailResponse) {
	response = &GetInferenceDetailResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetInferenceDetail(request *GetInferenceDetailRequest) string {
	return c.GetInferenceDetailWithContext(context.Background(), request)
}

func (c *Client) GetInferenceDetailSend(request *GetInferenceDetailRequest) (*GetInferenceDetailResponse, error) {
	statusCode, msg, err := c.GetInferenceDetailWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetInferenceDetailResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetInferenceDetailWithContext(ctx context.Context, request *GetInferenceDetailRequest) string {
	if request == nil {
		request = NewGetInferenceDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceDetailResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetInferenceDetailWithContextV2(ctx context.Context, request *GetInferenceDetailRequest) (int, string, error) {
	if request == nil {
		request = NewGetInferenceDetailRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetInferenceDetail")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetInferenceDetailResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartInferenceRequest() (request *StartInferenceRequest) {
	request = &StartInferenceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartInference")
	return
}

func NewStartInferenceResponse() (response *StartInferenceResponse) {
	response = &StartInferenceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartInference(request *StartInferenceRequest) string {
	return c.StartInferenceWithContext(context.Background(), request)
}

func (c *Client) StartInferenceSend(request *StartInferenceRequest) (*StartInferenceResponse, error) {
	statusCode, msg, err := c.StartInferenceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartInferenceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartInferenceWithContext(ctx context.Context, request *StartInferenceRequest) string {
	if request == nil {
		request = NewStartInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartInferenceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartInferenceWithContextV2(ctx context.Context, request *StartInferenceRequest) (int, string, error) {
	if request == nil {
		request = NewStartInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewStartInferenceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyInferenceRequest() (request *ModifyInferenceRequest) {
	request = &ModifyInferenceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyInference")
	return
}

func NewModifyInferenceResponse() (response *ModifyInferenceResponse) {
	response = &ModifyInferenceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyInference(request *ModifyInferenceRequest) string {
	return c.ModifyInferenceWithContext(context.Background(), request)
}

func (c *Client) ModifyInferenceSend(request *ModifyInferenceRequest) (*ModifyInferenceResponse, error) {
	statusCode, msg, err := c.ModifyInferenceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyInferenceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyInferenceWithContext(ctx context.Context, request *ModifyInferenceRequest) string {
	if request == nil {
		request = NewModifyInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyInferenceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyInferenceWithContextV2(ctx context.Context, request *ModifyInferenceRequest) (int, string, error) {
	if request == nil {
		request = NewModifyInferenceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyInference")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyInferenceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewSetInferenceReplicasRequest() (request *SetInferenceReplicasRequest) {
	request = &SetInferenceReplicasRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceReplicas")
	return
}

func NewSetInferenceReplicasResponse() (response *SetInferenceReplicasResponse) {
	response = &SetInferenceReplicasResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) SetInferenceReplicas(request *SetInferenceReplicasRequest) string {
	return c.SetInferenceReplicasWithContext(context.Background(), request)
}

func (c *Client) SetInferenceReplicasSend(request *SetInferenceReplicasRequest) (*SetInferenceReplicasResponse, error) {
	statusCode, msg, err := c.SetInferenceReplicasWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct SetInferenceReplicasResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) SetInferenceReplicasWithContext(ctx context.Context, request *SetInferenceReplicasRequest) string {
	if request == nil {
		request = NewSetInferenceReplicasRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceReplicas")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetInferenceReplicasResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) SetInferenceReplicasWithContextV2(ctx context.Context, request *SetInferenceReplicasRequest) (int, string, error) {
	if request == nil {
		request = NewSetInferenceReplicasRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetInferenceReplicas")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetInferenceReplicasResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeResourcePoolsRequest() (request *DescribeResourcePoolsRequest) {
	request = &DescribeResourcePoolsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePools")
	return
}

func NewDescribeResourcePoolsResponse() (response *DescribeResourcePoolsResponse) {
	response = &DescribeResourcePoolsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeResourcePools(request *DescribeResourcePoolsRequest) string {
	return c.DescribeResourcePoolsWithContext(context.Background(), request)
}

func (c *Client) DescribeResourcePoolsSend(request *DescribeResourcePoolsRequest) (*DescribeResourcePoolsResponse, error) {
	statusCode, msg, err := c.DescribeResourcePoolsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeResourcePoolsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeResourcePoolsWithContext(ctx context.Context, request *DescribeResourcePoolsRequest) string {
	if request == nil {
		request = NewDescribeResourcePoolsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePools")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeResourcePoolsWithContextV2(ctx context.Context, request *DescribeResourcePoolsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeResourcePoolsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePools")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeResourcePoolInstancesRequest() (request *DescribeResourcePoolInstancesRequest) {
	request = &DescribeResourcePoolInstancesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstances")
	return
}

func NewDescribeResourcePoolInstancesResponse() (response *DescribeResourcePoolInstancesResponse) {
	response = &DescribeResourcePoolInstancesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeResourcePoolInstances(request *DescribeResourcePoolInstancesRequest) string {
	return c.DescribeResourcePoolInstancesWithContext(context.Background(), request)
}

func (c *Client) DescribeResourcePoolInstancesSend(request *DescribeResourcePoolInstancesRequest) (*DescribeResourcePoolInstancesResponse, error) {
	statusCode, msg, err := c.DescribeResourcePoolInstancesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeResourcePoolInstancesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeResourcePoolInstancesWithContext(ctx context.Context, request *DescribeResourcePoolInstancesRequest) string {
	if request == nil {
		request = NewDescribeResourcePoolInstancesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstances")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstancesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeResourcePoolInstancesWithContextV2(ctx context.Context, request *DescribeResourcePoolInstancesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeResourcePoolInstancesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstances")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstancesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableKpfsComponentRequest() (request *EnableKpfsComponentRequest) {
	request = &EnableKpfsComponentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableKpfsComponent")
	return
}

func NewEnableKpfsComponentResponse() (response *EnableKpfsComponentResponse) {
	response = &EnableKpfsComponentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableKpfsComponent(request *EnableKpfsComponentRequest) string {
	return c.EnableKpfsComponentWithContext(context.Background(), request)
}

func (c *Client) EnableKpfsComponentSend(request *EnableKpfsComponentRequest) (*EnableKpfsComponentResponse, error) {
	statusCode, msg, err := c.EnableKpfsComponentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableKpfsComponentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableKpfsComponentWithContext(ctx context.Context, request *EnableKpfsComponentRequest) string {
	if request == nil {
		request = NewEnableKpfsComponentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableKpfsComponent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableKpfsComponentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableKpfsComponentWithContextV2(ctx context.Context, request *EnableKpfsComponentRequest) (int, string, error) {
	if request == nil {
		request = NewEnableKpfsComponentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableKpfsComponent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableKpfsComponentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateInferenceEndpointRequest() (request *CreateInferenceEndpointRequest) {
	request = &CreateInferenceEndpointRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateInferenceEndpoint")
	return
}

func NewCreateInferenceEndpointResponse() (response *CreateInferenceEndpointResponse) {
	response = &CreateInferenceEndpointResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateInferenceEndpoint(request *CreateInferenceEndpointRequest) string {
	return c.CreateInferenceEndpointWithContext(context.Background(), request)
}

func (c *Client) CreateInferenceEndpointSend(request *CreateInferenceEndpointRequest) (*CreateInferenceEndpointResponse, error) {
	statusCode, msg, err := c.CreateInferenceEndpointWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateInferenceEndpointResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateInferenceEndpointWithContext(ctx context.Context, request *CreateInferenceEndpointRequest) string {
	if request == nil {
		request = NewCreateInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateInferenceEndpointResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateInferenceEndpointWithContextV2(ctx context.Context, request *CreateInferenceEndpointRequest) (int, string, error) {
	if request == nil {
		request = NewCreateInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateInferenceEndpointResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeInferenceEndpointsRequest() (request *DescribeInferenceEndpointsRequest) {
	request = &DescribeInferenceEndpointsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceEndpoints")
	return
}

func NewDescribeInferenceEndpointsResponse() (response *DescribeInferenceEndpointsResponse) {
	response = &DescribeInferenceEndpointsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeInferenceEndpoints(request *DescribeInferenceEndpointsRequest) string {
	return c.DescribeInferenceEndpointsWithContext(context.Background(), request)
}

func (c *Client) DescribeInferenceEndpointsSend(request *DescribeInferenceEndpointsRequest) (*DescribeInferenceEndpointsResponse, error) {
	statusCode, msg, err := c.DescribeInferenceEndpointsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeInferenceEndpointsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeInferenceEndpointsWithContext(ctx context.Context, request *DescribeInferenceEndpointsRequest) string {
	if request == nil {
		request = NewDescribeInferenceEndpointsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceEndpoints")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferenceEndpointsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeInferenceEndpointsWithContextV2(ctx context.Context, request *DescribeInferenceEndpointsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeInferenceEndpointsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceEndpoints")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferenceEndpointsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableEndpointRateLimitRequest() (request *EnableEndpointRateLimitRequest) {
	request = &EnableEndpointRateLimitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointRateLimit")
	return
}

func NewEnableEndpointRateLimitResponse() (response *EnableEndpointRateLimitResponse) {
	response = &EnableEndpointRateLimitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableEndpointRateLimit(request *EnableEndpointRateLimitRequest) string {
	return c.EnableEndpointRateLimitWithContext(context.Background(), request)
}

func (c *Client) EnableEndpointRateLimitSend(request *EnableEndpointRateLimitRequest) (*EnableEndpointRateLimitResponse, error) {
	statusCode, msg, err := c.EnableEndpointRateLimitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableEndpointRateLimitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableEndpointRateLimitWithContext(ctx context.Context, request *EnableEndpointRateLimitRequest) string {
	if request == nil {
		request = NewEnableEndpointRateLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointRateLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableEndpointRateLimitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableEndpointRateLimitWithContextV2(ctx context.Context, request *EnableEndpointRateLimitRequest) (int, string, error) {
	if request == nil {
		request = NewEnableEndpointRateLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointRateLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableEndpointRateLimitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStartInferenceEndpointRequest() (request *StartInferenceEndpointRequest) {
	request = &StartInferenceEndpointRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StartInferenceEndpoint")
	return
}

func NewStartInferenceEndpointResponse() (response *StartInferenceEndpointResponse) {
	response = &StartInferenceEndpointResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StartInferenceEndpoint(request *StartInferenceEndpointRequest) string {
	return c.StartInferenceEndpointWithContext(context.Background(), request)
}

func (c *Client) StartInferenceEndpointSend(request *StartInferenceEndpointRequest) (*StartInferenceEndpointResponse, error) {
	statusCode, msg, err := c.StartInferenceEndpointWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StartInferenceEndpointResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StartInferenceEndpointWithContext(ctx context.Context, request *StartInferenceEndpointRequest) string {
	if request == nil {
		request = NewStartInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartInferenceEndpointResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StartInferenceEndpointWithContextV2(ctx context.Context, request *StartInferenceEndpointRequest) (int, string, error) {
	if request == nil {
		request = NewStartInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StartInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStartInferenceEndpointResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewStopInferenceEndpointRequest() (request *StopInferenceEndpointRequest) {
	request = &StopInferenceEndpointRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "StopInferenceEndpoint")
	return
}

func NewStopInferenceEndpointResponse() (response *StopInferenceEndpointResponse) {
	response = &StopInferenceEndpointResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) StopInferenceEndpoint(request *StopInferenceEndpointRequest) string {
	return c.StopInferenceEndpointWithContext(context.Background(), request)
}

func (c *Client) StopInferenceEndpointSend(request *StopInferenceEndpointRequest) (*StopInferenceEndpointResponse, error) {
	statusCode, msg, err := c.StopInferenceEndpointWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct StopInferenceEndpointResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) StopInferenceEndpointWithContext(ctx context.Context, request *StopInferenceEndpointRequest) string {
	if request == nil {
		request = NewStopInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStopInferenceEndpointResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) StopInferenceEndpointWithContextV2(ctx context.Context, request *StopInferenceEndpointRequest) (int, string, error) {
	if request == nil {
		request = NewStopInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "StopInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewStopInferenceEndpointResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteInferenceEndpointRequest() (request *DeleteInferenceEndpointRequest) {
	request = &DeleteInferenceEndpointRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteInferenceEndpoint")
	return
}

func NewDeleteInferenceEndpointResponse() (response *DeleteInferenceEndpointResponse) {
	response = &DeleteInferenceEndpointResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteInferenceEndpoint(request *DeleteInferenceEndpointRequest) string {
	return c.DeleteInferenceEndpointWithContext(context.Background(), request)
}

func (c *Client) DeleteInferenceEndpointSend(request *DeleteInferenceEndpointRequest) (*DeleteInferenceEndpointResponse, error) {
	statusCode, msg, err := c.DeleteInferenceEndpointWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteInferenceEndpointResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteInferenceEndpointWithContext(ctx context.Context, request *DeleteInferenceEndpointRequest) string {
	if request == nil {
		request = NewDeleteInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteInferenceEndpointResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteInferenceEndpointWithContextV2(ctx context.Context, request *DeleteInferenceEndpointRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteInferenceEndpointRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteInferenceEndpoint")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteInferenceEndpointResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDisableEndpointRateLimitRequest() (request *DisableEndpointRateLimitRequest) {
	request = &DisableEndpointRateLimitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointRateLimit")
	return
}

func NewDisableEndpointRateLimitResponse() (response *DisableEndpointRateLimitResponse) {
	response = &DisableEndpointRateLimitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DisableEndpointRateLimit(request *DisableEndpointRateLimitRequest) string {
	return c.DisableEndpointRateLimitWithContext(context.Background(), request)
}

func (c *Client) DisableEndpointRateLimitSend(request *DisableEndpointRateLimitRequest) (*DisableEndpointRateLimitResponse, error) {
	statusCode, msg, err := c.DisableEndpointRateLimitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DisableEndpointRateLimitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DisableEndpointRateLimitWithContext(ctx context.Context, request *DisableEndpointRateLimitRequest) string {
	if request == nil {
		request = NewDisableEndpointRateLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointRateLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableEndpointRateLimitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DisableEndpointRateLimitWithContextV2(ctx context.Context, request *DisableEndpointRateLimitRequest) (int, string, error) {
	if request == nil {
		request = NewDisableEndpointRateLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointRateLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableEndpointRateLimitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeResourcePoolInstanceTasksRequest() (request *DescribeResourcePoolInstanceTasksRequest) {
	request = &DescribeResourcePoolInstanceTasksRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceTasks")
	return
}

func NewDescribeResourcePoolInstanceTasksResponse() (response *DescribeResourcePoolInstanceTasksResponse) {
	response = &DescribeResourcePoolInstanceTasksResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeResourcePoolInstanceTasks(request *DescribeResourcePoolInstanceTasksRequest) string {
	return c.DescribeResourcePoolInstanceTasksWithContext(context.Background(), request)
}

func (c *Client) DescribeResourcePoolInstanceTasksSend(request *DescribeResourcePoolInstanceTasksRequest) (*DescribeResourcePoolInstanceTasksResponse, error) {
	statusCode, msg, err := c.DescribeResourcePoolInstanceTasksWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeResourcePoolInstanceTasksResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeResourcePoolInstanceTasksWithContext(ctx context.Context, request *DescribeResourcePoolInstanceTasksRequest) string {
	if request == nil {
		request = NewDescribeResourcePoolInstanceTasksRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceTasks")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstanceTasksResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeResourcePoolInstanceTasksWithContextV2(ctx context.Context, request *DescribeResourcePoolInstanceTasksRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeResourcePoolInstanceTasksRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceTasks")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstanceTasksResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewSetKcrPersonalTokenRequest() (request *SetKcrPersonalTokenRequest) {
	request = &SetKcrPersonalTokenRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "SetKcrPersonalToken")
	return
}

func NewSetKcrPersonalTokenResponse() (response *SetKcrPersonalTokenResponse) {
	response = &SetKcrPersonalTokenResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) SetKcrPersonalToken(request *SetKcrPersonalTokenRequest) string {
	return c.SetKcrPersonalTokenWithContext(context.Background(), request)
}

func (c *Client) SetKcrPersonalTokenSend(request *SetKcrPersonalTokenRequest) (*SetKcrPersonalTokenResponse, error) {
	statusCode, msg, err := c.SetKcrPersonalTokenWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct SetKcrPersonalTokenResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) SetKcrPersonalTokenWithContext(ctx context.Context, request *SetKcrPersonalTokenRequest) string {
	if request == nil {
		request = NewSetKcrPersonalTokenRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetKcrPersonalToken")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetKcrPersonalTokenResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) SetKcrPersonalTokenWithContextV2(ctx context.Context, request *SetKcrPersonalTokenRequest) (int, string, error) {
	if request == nil {
		request = NewSetKcrPersonalTokenRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "SetKcrPersonalToken")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewSetKcrPersonalTokenResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeQueuesRequest() (request *DescribeQueuesRequest) {
	request = &DescribeQueuesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeQueues")
	return
}

func NewDescribeQueuesResponse() (response *DescribeQueuesResponse) {
	response = &DescribeQueuesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeQueues(request *DescribeQueuesRequest) string {
	return c.DescribeQueuesWithContext(context.Background(), request)
}

func (c *Client) DescribeQueuesSend(request *DescribeQueuesRequest) (*DescribeQueuesResponse, error) {
	statusCode, msg, err := c.DescribeQueuesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeQueuesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeQueuesWithContext(ctx context.Context, request *DescribeQueuesRequest) string {
	if request == nil {
		request = NewDescribeQueuesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeQueues")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeQueuesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeQueuesWithContextV2(ctx context.Context, request *DescribeQueuesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeQueuesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeQueues")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeQueuesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateQueueRequest() (request *CreateQueueRequest) {
	request = &CreateQueueRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateQueue")
	return
}

func NewCreateQueueResponse() (response *CreateQueueResponse) {
	response = &CreateQueueResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateQueue(request *CreateQueueRequest) string {
	return c.CreateQueueWithContext(context.Background(), request)
}

func (c *Client) CreateQueueSend(request *CreateQueueRequest) (*CreateQueueResponse, error) {
	statusCode, msg, err := c.CreateQueueWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateQueueResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateQueueWithContext(ctx context.Context, request *CreateQueueRequest) string {
	if request == nil {
		request = NewCreateQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateQueueResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateQueueWithContextV2(ctx context.Context, request *CreateQueueRequest) (int, string, error) {
	if request == nil {
		request = NewCreateQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateQueueResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyQueueRequest() (request *ModifyQueueRequest) {
	request = &ModifyQueueRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyQueue")
	return
}

func NewModifyQueueResponse() (response *ModifyQueueResponse) {
	response = &ModifyQueueResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyQueue(request *ModifyQueueRequest) string {
	return c.ModifyQueueWithContext(context.Background(), request)
}

func (c *Client) ModifyQueueSend(request *ModifyQueueRequest) (*ModifyQueueResponse, error) {
	statusCode, msg, err := c.ModifyQueueWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyQueueResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyQueueWithContext(ctx context.Context, request *ModifyQueueRequest) string {
	if request == nil {
		request = NewModifyQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyQueueResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyQueueWithContextV2(ctx context.Context, request *ModifyQueueRequest) (int, string, error) {
	if request == nil {
		request = NewModifyQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyQueueResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteQueueRequest() (request *DeleteQueueRequest) {
	request = &DeleteQueueRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteQueue")
	return
}

func NewDeleteQueueResponse() (response *DeleteQueueResponse) {
	response = &DeleteQueueResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteQueue(request *DeleteQueueRequest) string {
	return c.DeleteQueueWithContext(context.Background(), request)
}

func (c *Client) DeleteQueueSend(request *DeleteQueueRequest) (*DeleteQueueResponse, error) {
	statusCode, msg, err := c.DeleteQueueWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteQueueResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteQueueWithContext(ctx context.Context, request *DeleteQueueRequest) string {
	if request == nil {
		request = NewDeleteQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteQueueResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteQueueWithContextV2(ctx context.Context, request *DeleteQueueRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteQueueRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteQueue")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteQueueResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddQueueAccessUserRequest() (request *AddQueueAccessUserRequest) {
	request = &AddQueueAccessUserRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddQueueAccessUser")
	return
}

func NewAddQueueAccessUserResponse() (response *AddQueueAccessUserResponse) {
	response = &AddQueueAccessUserResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddQueueAccessUser(request *AddQueueAccessUserRequest) string {
	return c.AddQueueAccessUserWithContext(context.Background(), request)
}

func (c *Client) AddQueueAccessUserSend(request *AddQueueAccessUserRequest) (*AddQueueAccessUserResponse, error) {
	statusCode, msg, err := c.AddQueueAccessUserWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddQueueAccessUserResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddQueueAccessUserWithContext(ctx context.Context, request *AddQueueAccessUserRequest) string {
	if request == nil {
		request = NewAddQueueAccessUserRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddQueueAccessUser")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewAddQueueAccessUserResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddQueueAccessUserWithContextV2(ctx context.Context, request *AddQueueAccessUserRequest) (int, string, error) {
	if request == nil {
		request = NewAddQueueAccessUserRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddQueueAccessUser")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewAddQueueAccessUserResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemoveQueueAccessUserRequest() (request *RemoveQueueAccessUserRequest) {
	request = &RemoveQueueAccessUserRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemoveQueueAccessUser")
	return
}

func NewRemoveQueueAccessUserResponse() (response *RemoveQueueAccessUserResponse) {
	response = &RemoveQueueAccessUserResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemoveQueueAccessUser(request *RemoveQueueAccessUserRequest) string {
	return c.RemoveQueueAccessUserWithContext(context.Background(), request)
}

func (c *Client) RemoveQueueAccessUserSend(request *RemoveQueueAccessUserRequest) (*RemoveQueueAccessUserResponse, error) {
	statusCode, msg, err := c.RemoveQueueAccessUserWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemoveQueueAccessUserResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemoveQueueAccessUserWithContext(ctx context.Context, request *RemoveQueueAccessUserRequest) string {
	if request == nil {
		request = NewRemoveQueueAccessUserRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveQueueAccessUser")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRemoveQueueAccessUserResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemoveQueueAccessUserWithContextV2(ctx context.Context, request *RemoveQueueAccessUserRequest) (int, string, error) {
	if request == nil {
		request = NewRemoveQueueAccessUserRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveQueueAccessUser")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRemoveQueueAccessUserResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateAgentProductRequest() (request *CreateAgentProductRequest) {
	request = &CreateAgentProductRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateAgentProduct")
	return
}

func NewCreateAgentProductResponse() (response *CreateAgentProductResponse) {
	response = &CreateAgentProductResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateAgentProduct(request *CreateAgentProductRequest) string {
	return c.CreateAgentProductWithContext(context.Background(), request)
}

func (c *Client) CreateAgentProductSend(request *CreateAgentProductRequest) (*CreateAgentProductResponse, error) {
	statusCode, msg, err := c.CreateAgentProductWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateAgentProductResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateAgentProductWithContext(ctx context.Context, request *CreateAgentProductRequest) string {
	if request == nil {
		request = NewCreateAgentProductRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateAgentProduct")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateAgentProductResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateAgentProductWithContextV2(ctx context.Context, request *CreateAgentProductRequest) (int, string, error) {
	if request == nil {
		request = NewCreateAgentProductRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateAgentProduct")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateAgentProductResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListAgentsRequest() (request *ListAgentsRequest) {
	request = &ListAgentsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListAgents")
	return
}

func NewListAgentsResponse() (response *ListAgentsResponse) {
	response = &ListAgentsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListAgents(request *ListAgentsRequest) string {
	return c.ListAgentsWithContext(context.Background(), request)
}

func (c *Client) ListAgentsSend(request *ListAgentsRequest) (*ListAgentsResponse, error) {
	statusCode, msg, err := c.ListAgentsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListAgentsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListAgentsWithContext(ctx context.Context, request *ListAgentsRequest) string {
	if request == nil {
		request = NewListAgentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListAgents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListAgentsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListAgentsWithContextV2(ctx context.Context, request *ListAgentsRequest) (int, string, error) {
	if request == nil {
		request = NewListAgentsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListAgents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListAgentsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetAgentRequest() (request *GetAgentRequest) {
	request = &GetAgentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetAgent")
	return
}

func NewGetAgentResponse() (response *GetAgentResponse) {
	response = &GetAgentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetAgent(request *GetAgentRequest) string {
	return c.GetAgentWithContext(context.Background(), request)
}

func (c *Client) GetAgentSend(request *GetAgentRequest) (*GetAgentResponse, error) {
	statusCode, msg, err := c.GetAgentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetAgentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetAgentWithContext(ctx context.Context, request *GetAgentRequest) string {
	if request == nil {
		request = NewGetAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetAgentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetAgentWithContextV2(ctx context.Context, request *GetAgentRequest) (int, string, error) {
	if request == nil {
		request = NewGetAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetAgentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateAgentRequest() (request *UpdateAgentRequest) {
	request = &UpdateAgentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateAgent")
	return
}

func NewUpdateAgentResponse() (response *UpdateAgentResponse) {
	response = &UpdateAgentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateAgent(request *UpdateAgentRequest) string {
	return c.UpdateAgentWithContext(context.Background(), request)
}

func (c *Client) UpdateAgentSend(request *UpdateAgentRequest) (*UpdateAgentResponse, error) {
	statusCode, msg, err := c.UpdateAgentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateAgentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateAgentWithContext(ctx context.Context, request *UpdateAgentRequest) string {
	if request == nil {
		request = NewUpdateAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewUpdateAgentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateAgentWithContextV2(ctx context.Context, request *UpdateAgentRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewUpdateAgentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteAgentRequest() (request *DeleteAgentRequest) {
	request = &DeleteAgentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteAgent")
	return
}

func NewDeleteAgentResponse() (response *DeleteAgentResponse) {
	response = &DeleteAgentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteAgent(request *DeleteAgentRequest) string {
	return c.DeleteAgentWithContext(context.Background(), request)
}

func (c *Client) DeleteAgentSend(request *DeleteAgentRequest) (*DeleteAgentResponse, error) {
	statusCode, msg, err := c.DeleteAgentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteAgentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteAgentWithContext(ctx context.Context, request *DeleteAgentRequest) string {
	if request == nil {
		request = NewDeleteAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAgentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteAgentWithContextV2(ctx context.Context, request *DeleteAgentRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAgentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListVersionsRequest() (request *ListVersionsRequest) {
	request = &ListVersionsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListVersions")
	return
}

func NewListVersionsResponse() (response *ListVersionsResponse) {
	response = &ListVersionsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListVersions(request *ListVersionsRequest) string {
	return c.ListVersionsWithContext(context.Background(), request)
}

func (c *Client) ListVersionsSend(request *ListVersionsRequest) (*ListVersionsResponse, error) {
	statusCode, msg, err := c.ListVersionsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListVersionsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListVersionsWithContext(ctx context.Context, request *ListVersionsRequest) string {
	if request == nil {
		request = NewListVersionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListVersions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListVersionsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListVersionsWithContextV2(ctx context.Context, request *ListVersionsRequest) (int, string, error) {
	if request == nil {
		request = NewListVersionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListVersions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListVersionsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRollbackVersionRequest() (request *RollbackVersionRequest) {
	request = &RollbackVersionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RollbackVersion")
	return
}

func NewRollbackVersionResponse() (response *RollbackVersionResponse) {
	response = &RollbackVersionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RollbackVersion(request *RollbackVersionRequest) string {
	return c.RollbackVersionWithContext(context.Background(), request)
}

func (c *Client) RollbackVersionSend(request *RollbackVersionRequest) (*RollbackVersionResponse, error) {
	statusCode, msg, err := c.RollbackVersionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RollbackVersionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RollbackVersionWithContext(ctx context.Context, request *RollbackVersionRequest) string {
	if request == nil {
		request = NewRollbackVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RollbackVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRollbackVersionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RollbackVersionWithContextV2(ctx context.Context, request *RollbackVersionRequest) (int, string, error) {
	if request == nil {
		request = NewRollbackVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RollbackVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRollbackVersionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRunAgentRequest() (request *RunAgentRequest) {
	request = &RunAgentRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RunAgent")
	return
}

func NewRunAgentResponse() (response *RunAgentResponse) {
	response = &RunAgentResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RunAgent(request *RunAgentRequest) string {
	return c.RunAgentWithContext(context.Background(), request)
}

func (c *Client) RunAgentSend(request *RunAgentRequest) (*RunAgentResponse, error) {
	statusCode, msg, err := c.RunAgentWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RunAgentResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RunAgentWithContext(ctx context.Context, request *RunAgentRequest) string {
	if request == nil {
		request = NewRunAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RunAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRunAgentResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RunAgentWithContextV2(ctx context.Context, request *RunAgentRequest) (int, string, error) {
	if request == nil {
		request = NewRunAgentRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RunAgent")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewRunAgentResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeModelTypesRequest() (request *DescribeModelTypesRequest) {
	request = &DescribeModelTypesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelTypes")
	return
}

func NewDescribeModelTypesResponse() (response *DescribeModelTypesResponse) {
	response = &DescribeModelTypesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeModelTypes(request *DescribeModelTypesRequest) string {
	return c.DescribeModelTypesWithContext(context.Background(), request)
}

func (c *Client) DescribeModelTypesSend(request *DescribeModelTypesRequest) (*DescribeModelTypesResponse, error) {
	statusCode, msg, err := c.DescribeModelTypesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeModelTypesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeModelTypesWithContext(ctx context.Context, request *DescribeModelTypesRequest) string {
	if request == nil {
		request = NewDescribeModelTypesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelTypes")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelTypesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeModelTypesWithContextV2(ctx context.Context, request *DescribeModelTypesRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeModelTypesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeModelTypes")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeModelTypesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewEnableEndpointQuotaLimitRequest() (request *EnableEndpointQuotaLimitRequest) {
	request = &EnableEndpointQuotaLimitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointQuotaLimit")
	return
}

func NewEnableEndpointQuotaLimitResponse() (response *EnableEndpointQuotaLimitResponse) {
	response = &EnableEndpointQuotaLimitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) EnableEndpointQuotaLimit(request *EnableEndpointQuotaLimitRequest) string {
	return c.EnableEndpointQuotaLimitWithContext(context.Background(), request)
}

func (c *Client) EnableEndpointQuotaLimitSend(request *EnableEndpointQuotaLimitRequest) (*EnableEndpointQuotaLimitResponse, error) {
	statusCode, msg, err := c.EnableEndpointQuotaLimitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct EnableEndpointQuotaLimitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) EnableEndpointQuotaLimitWithContext(ctx context.Context, request *EnableEndpointQuotaLimitRequest) string {
	if request == nil {
		request = NewEnableEndpointQuotaLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointQuotaLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableEndpointQuotaLimitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) EnableEndpointQuotaLimitWithContextV2(ctx context.Context, request *EnableEndpointQuotaLimitRequest) (int, string, error) {
	if request == nil {
		request = NewEnableEndpointQuotaLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "EnableEndpointQuotaLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewEnableEndpointQuotaLimitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDisableEndpointQuotaLimitRequest() (request *DisableEndpointQuotaLimitRequest) {
	request = &DisableEndpointQuotaLimitRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointQuotaLimit")
	return
}

func NewDisableEndpointQuotaLimitResponse() (response *DisableEndpointQuotaLimitResponse) {
	response = &DisableEndpointQuotaLimitResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DisableEndpointQuotaLimit(request *DisableEndpointQuotaLimitRequest) string {
	return c.DisableEndpointQuotaLimitWithContext(context.Background(), request)
}

func (c *Client) DisableEndpointQuotaLimitSend(request *DisableEndpointQuotaLimitRequest) (*DisableEndpointQuotaLimitResponse, error) {
	statusCode, msg, err := c.DisableEndpointQuotaLimitWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DisableEndpointQuotaLimitResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DisableEndpointQuotaLimitWithContext(ctx context.Context, request *DisableEndpointQuotaLimitRequest) string {
	if request == nil {
		request = NewDisableEndpointQuotaLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointQuotaLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableEndpointQuotaLimitResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DisableEndpointQuotaLimitWithContextV2(ctx context.Context, request *DisableEndpointQuotaLimitRequest) (int, string, error) {
	if request == nil {
		request = NewDisableEndpointQuotaLimitRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DisableEndpointQuotaLimit")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDisableEndpointQuotaLimitResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetQueueMemberRequest() (request *GetQueueMemberRequest) {
	request = &GetQueueMemberRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetQueueMember")
	return
}

func NewGetQueueMemberResponse() (response *GetQueueMemberResponse) {
	response = &GetQueueMemberResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetQueueMember(request *GetQueueMemberRequest) string {
	return c.GetQueueMemberWithContext(context.Background(), request)
}

func (c *Client) GetQueueMemberSend(request *GetQueueMemberRequest) (*GetQueueMemberResponse, error) {
	statusCode, msg, err := c.GetQueueMemberWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetQueueMemberResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetQueueMemberWithContext(ctx context.Context, request *GetQueueMemberRequest) string {
	if request == nil {
		request = NewGetQueueMemberRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetQueueMember")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetQueueMemberResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetQueueMemberWithContextV2(ctx context.Context, request *GetQueueMemberRequest) (int, string, error) {
	if request == nil {
		request = NewGetQueueMemberRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetQueueMember")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetQueueMemberResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeInferencePodsRequest() (request *DescribeInferencePodsRequest) {
	request = &DescribeInferencePodsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferencePods")
	return
}

func NewDescribeInferencePodsResponse() (response *DescribeInferencePodsResponse) {
	response = &DescribeInferencePodsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeInferencePods(request *DescribeInferencePodsRequest) string {
	return c.DescribeInferencePodsWithContext(context.Background(), request)
}

func (c *Client) DescribeInferencePodsSend(request *DescribeInferencePodsRequest) (*DescribeInferencePodsResponse, error) {
	statusCode, msg, err := c.DescribeInferencePodsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeInferencePodsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeInferencePodsWithContext(ctx context.Context, request *DescribeInferencePodsRequest) string {
	if request == nil {
		request = NewDescribeInferencePodsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferencePods")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferencePodsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeInferencePodsWithContextV2(ctx context.Context, request *DescribeInferencePodsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeInferencePodsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferencePods")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeInferencePodsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSessionRequest() (request *CreateSessionRequest) {
	request = &CreateSessionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSession")
	return
}

func NewCreateSessionResponse() (response *CreateSessionResponse) {
	response = &CreateSessionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSession(request *CreateSessionRequest) string {
	return c.CreateSessionWithContext(context.Background(), request)
}

func (c *Client) CreateSessionSend(request *CreateSessionRequest) (*CreateSessionResponse, error) {
	statusCode, msg, err := c.CreateSessionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSessionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSessionWithContext(ctx context.Context, request *CreateSessionRequest) string {
	if request == nil {
		request = NewCreateSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateSessionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSessionWithContextV2(ctx context.Context, request *CreateSessionRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateSessionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSessionRequest() (request *GetSessionRequest) {
	request = &GetSessionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSession")
	return
}

func NewGetSessionResponse() (response *GetSessionResponse) {
	response = &GetSessionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSession(request *GetSessionRequest) string {
	return c.GetSessionWithContext(context.Background(), request)
}

func (c *Client) GetSessionSend(request *GetSessionRequest) (*GetSessionResponse, error) {
	statusCode, msg, err := c.GetSessionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSessionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSessionWithContext(ctx context.Context, request *GetSessionRequest) string {
	if request == nil {
		request = NewGetSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSessionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSessionWithContextV2(ctx context.Context, request *GetSessionRequest) (int, string, error) {
	if request == nil {
		request = NewGetSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSessionResponse()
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
	request.SetContentType("application/x-www-form-urlencoded")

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
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSessionsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSessionRequest() (request *DeleteSessionRequest) {
	request = &DeleteSessionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSession")
	return
}

func NewDeleteSessionResponse() (response *DeleteSessionResponse) {
	response = &DeleteSessionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSession(request *DeleteSessionRequest) string {
	return c.DeleteSessionWithContext(context.Background(), request)
}

func (c *Client) DeleteSessionSend(request *DeleteSessionRequest) (*DeleteSessionResponse, error) {
	statusCode, msg, err := c.DeleteSessionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSessionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSessionWithContext(ctx context.Context, request *DeleteSessionRequest) string {
	if request == nil {
		request = NewDeleteSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSessionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSessionWithContextV2(ctx context.Context, request *DeleteSessionRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSessionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSession")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSessionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSkillVersionsRequest() (request *ListSkillVersionsRequest) {
	request = &ListSkillVersionsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSkillVersions")
	return
}

func NewListSkillVersionsResponse() (response *ListSkillVersionsResponse) {
	response = &ListSkillVersionsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSkillVersions(request *ListSkillVersionsRequest) string {
	return c.ListSkillVersionsWithContext(context.Background(), request)
}

func (c *Client) ListSkillVersionsSend(request *ListSkillVersionsRequest) (*ListSkillVersionsResponse, error) {
	statusCode, msg, err := c.ListSkillVersionsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSkillVersionsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSkillVersionsWithContext(ctx context.Context, request *ListSkillVersionsRequest) string {
	if request == nil {
		request = NewListSkillVersionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillVersions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillVersionsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSkillVersionsWithContextV2(ctx context.Context, request *ListSkillVersionsRequest) (int, string, error) {
	if request == nil {
		request = NewListSkillVersionsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillVersions")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillVersionsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSkillRequest() (request *GetSkillRequest) {
	request = &GetSkillRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSkill")
	return
}

func NewGetSkillResponse() (response *GetSkillResponse) {
	response = &GetSkillResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSkill(request *GetSkillRequest) string {
	return c.GetSkillWithContext(context.Background(), request)
}

func (c *Client) GetSkillSend(request *GetSkillRequest) (*GetSkillResponse, error) {
	statusCode, msg, err := c.GetSkillWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSkillResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSkillWithContext(ctx context.Context, request *GetSkillRequest) string {
	if request == nil {
		request = NewGetSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSkillWithContextV2(ctx context.Context, request *GetSkillRequest) (int, string, error) {
	if request == nil {
		request = NewGetSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSkillsRequest() (request *ListSkillsRequest) {
	request = &ListSkillsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSkills")
	return
}

func NewListSkillsResponse() (response *ListSkillsResponse) {
	response = &ListSkillsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSkills(request *ListSkillsRequest) string {
	return c.ListSkillsWithContext(context.Background(), request)
}

func (c *Client) ListSkillsSend(request *ListSkillsRequest) (*ListSkillsResponse, error) {
	statusCode, msg, err := c.ListSkillsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSkillsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSkillsWithContext(ctx context.Context, request *ListSkillsRequest) string {
	if request == nil {
		request = NewListSkillsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkills")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSkillsWithContextV2(ctx context.Context, request *ListSkillsRequest) (int, string, error) {
	if request == nil {
		request = NewListSkillsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkills")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSkillSpacesRequest() (request *ListSkillSpacesRequest) {
	request = &ListSkillSpacesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSkillSpaces")
	return
}

func NewListSkillSpacesResponse() (response *ListSkillSpacesResponse) {
	response = &ListSkillSpacesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSkillSpaces(request *ListSkillSpacesRequest) string {
	return c.ListSkillSpacesWithContext(context.Background(), request)
}

func (c *Client) ListSkillSpacesSend(request *ListSkillSpacesRequest) (*ListSkillSpacesResponse, error) {
	statusCode, msg, err := c.ListSkillSpacesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSkillSpacesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSkillSpacesWithContext(ctx context.Context, request *ListSkillSpacesRequest) string {
	if request == nil {
		request = NewListSkillSpacesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillSpaces")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillSpacesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSkillSpacesWithContextV2(ctx context.Context, request *ListSkillSpacesRequest) (int, string, error) {
	if request == nil {
		request = NewListSkillSpacesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillSpaces")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillSpacesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSkillsBySkillSpaceRequest() (request *ListSkillsBySkillSpaceRequest) {
	request = &ListSkillsBySkillSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSkillsBySkillSpace")
	return
}

func NewListSkillsBySkillSpaceResponse() (response *ListSkillsBySkillSpaceResponse) {
	response = &ListSkillsBySkillSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSkillsBySkillSpace(request *ListSkillsBySkillSpaceRequest) string {
	return c.ListSkillsBySkillSpaceWithContext(context.Background(), request)
}

func (c *Client) ListSkillsBySkillSpaceSend(request *ListSkillsBySkillSpaceRequest) (*ListSkillsBySkillSpaceResponse, error) {
	statusCode, msg, err := c.ListSkillsBySkillSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSkillsBySkillSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSkillsBySkillSpaceWithContext(ctx context.Context, request *ListSkillsBySkillSpaceRequest) string {
	if request == nil {
		request = NewListSkillsBySkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillsBySkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillsBySkillSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSkillsBySkillSpaceWithContextV2(ctx context.Context, request *ListSkillsBySkillSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewListSkillsBySkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSkillsBySkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSkillsBySkillSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSkillRequest() (request *CreateSkillRequest) {
	request = &CreateSkillRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSkill")
	return
}

func NewCreateSkillResponse() (response *CreateSkillResponse) {
	response = &CreateSkillResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSkill(request *CreateSkillRequest) string {
	return c.CreateSkillWithContext(context.Background(), request)
}

func (c *Client) CreateSkillSend(request *CreateSkillRequest) (*CreateSkillResponse, error) {
	statusCode, msg, err := c.CreateSkillWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSkillResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSkillWithContext(ctx context.Context, request *CreateSkillRequest) string {
	if request == nil {
		request = NewCreateSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSkillResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSkillWithContextV2(ctx context.Context, request *CreateSkillRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSkillResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSkillVersionRequest() (request *CreateSkillVersionRequest) {
	request = &CreateSkillVersionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillVersion")
	return
}

func NewCreateSkillVersionResponse() (response *CreateSkillVersionResponse) {
	response = &CreateSkillVersionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSkillVersion(request *CreateSkillVersionRequest) string {
	return c.CreateSkillVersionWithContext(context.Background(), request)
}

func (c *Client) CreateSkillVersionSend(request *CreateSkillVersionRequest) (*CreateSkillVersionResponse, error) {
	statusCode, msg, err := c.CreateSkillVersionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSkillVersionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSkillVersionWithContext(ctx context.Context, request *CreateSkillVersionRequest) string {
	if request == nil {
		request = NewCreateSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSkillVersionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSkillVersionWithContextV2(ctx context.Context, request *CreateSkillVersionRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateSkillVersionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSkillVersionTreeRequest() (request *GetSkillVersionTreeRequest) {
	request = &GetSkillVersionTreeRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSkillVersionTree")
	return
}

func NewGetSkillVersionTreeResponse() (response *GetSkillVersionTreeResponse) {
	response = &GetSkillVersionTreeResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSkillVersionTree(request *GetSkillVersionTreeRequest) string {
	return c.GetSkillVersionTreeWithContext(context.Background(), request)
}

func (c *Client) GetSkillVersionTreeSend(request *GetSkillVersionTreeRequest) (*GetSkillVersionTreeResponse, error) {
	statusCode, msg, err := c.GetSkillVersionTreeWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSkillVersionTreeResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSkillVersionTreeWithContext(ctx context.Context, request *GetSkillVersionTreeRequest) string {
	if request == nil {
		request = NewGetSkillVersionTreeRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillVersionTree")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillVersionTreeResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSkillVersionTreeWithContextV2(ctx context.Context, request *GetSkillVersionTreeRequest) (int, string, error) {
	if request == nil {
		request = NewGetSkillVersionTreeRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillVersionTree")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillVersionTreeResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSkillUploadUrlRequest() (request *GetSkillUploadUrlRequest) {
	request = &GetSkillUploadUrlRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSkillUploadUrl")
	return
}

func NewGetSkillUploadUrlResponse() (response *GetSkillUploadUrlResponse) {
	response = &GetSkillUploadUrlResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSkillUploadUrl(request *GetSkillUploadUrlRequest) string {
	return c.GetSkillUploadUrlWithContext(context.Background(), request)
}

func (c *Client) GetSkillUploadUrlSend(request *GetSkillUploadUrlRequest) (*GetSkillUploadUrlResponse, error) {
	statusCode, msg, err := c.GetSkillUploadUrlWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSkillUploadUrlResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSkillUploadUrlWithContext(ctx context.Context, request *GetSkillUploadUrlRequest) string {
	if request == nil {
		request = NewGetSkillUploadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillUploadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillUploadUrlResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSkillUploadUrlWithContextV2(ctx context.Context, request *GetSkillUploadUrlRequest) (int, string, error) {
	if request == nil {
		request = NewGetSkillUploadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillUploadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillUploadUrlResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSkillVersionRequest() (request *DeleteSkillVersionRequest) {
	request = &DeleteSkillVersionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillVersion")
	return
}

func NewDeleteSkillVersionResponse() (response *DeleteSkillVersionResponse) {
	response = &DeleteSkillVersionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSkillVersion(request *DeleteSkillVersionRequest) string {
	return c.DeleteSkillVersionWithContext(context.Background(), request)
}

func (c *Client) DeleteSkillVersionSend(request *DeleteSkillVersionRequest) (*DeleteSkillVersionResponse, error) {
	statusCode, msg, err := c.DeleteSkillVersionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSkillVersionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSkillVersionWithContext(ctx context.Context, request *DeleteSkillVersionRequest) string {
	if request == nil {
		request = NewDeleteSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSkillVersionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSkillVersionWithContextV2(ctx context.Context, request *DeleteSkillVersionRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSkillVersionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateSkillRequest() (request *UpdateSkillRequest) {
	request = &UpdateSkillRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkill")
	return
}

func NewUpdateSkillResponse() (response *UpdateSkillResponse) {
	response = &UpdateSkillResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateSkill(request *UpdateSkillRequest) string {
	return c.UpdateSkillWithContext(context.Background(), request)
}

func (c *Client) UpdateSkillSend(request *UpdateSkillRequest) (*UpdateSkillResponse, error) {
	statusCode, msg, err := c.UpdateSkillWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateSkillResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateSkillWithContext(ctx context.Context, request *UpdateSkillRequest) string {
	if request == nil {
		request = NewUpdateSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSkillResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateSkillWithContextV2(ctx context.Context, request *UpdateSkillRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSkillResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSkillRequest() (request *DeleteSkillRequest) {
	request = &DeleteSkillRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkill")
	return
}

func NewDeleteSkillResponse() (response *DeleteSkillResponse) {
	response = &DeleteSkillResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSkill(request *DeleteSkillRequest) string {
	return c.DeleteSkillWithContext(context.Background(), request)
}

func (c *Client) DeleteSkillSend(request *DeleteSkillRequest) (*DeleteSkillResponse, error) {
	statusCode, msg, err := c.DeleteSkillWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSkillResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSkillWithContext(ctx context.Context, request *DeleteSkillRequest) string {
	if request == nil {
		request = NewDeleteSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSkillResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSkillWithContextV2(ctx context.Context, request *DeleteSkillRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSkillRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkill")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDeleteSkillResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewUpdateSkillSpaceSkillVersionRequest() (request *UpdateSkillSpaceSkillVersionRequest) {
	request = &UpdateSkillSpaceSkillVersionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkillSpaceSkillVersion")
	return
}

func NewUpdateSkillSpaceSkillVersionResponse() (response *UpdateSkillSpaceSkillVersionResponse) {
	response = &UpdateSkillSpaceSkillVersionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) UpdateSkillSpaceSkillVersion(request *UpdateSkillSpaceSkillVersionRequest) string {
	return c.UpdateSkillSpaceSkillVersionWithContext(context.Background(), request)
}

func (c *Client) UpdateSkillSpaceSkillVersionSend(request *UpdateSkillSpaceSkillVersionRequest) (*UpdateSkillSpaceSkillVersionResponse, error) {
	statusCode, msg, err := c.UpdateSkillSpaceSkillVersionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct UpdateSkillSpaceSkillVersionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) UpdateSkillSpaceSkillVersionWithContext(ctx context.Context, request *UpdateSkillSpaceSkillVersionRequest) string {
	if request == nil {
		request = NewUpdateSkillSpaceSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkillSpaceSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSkillSpaceSkillVersionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) UpdateSkillSpaceSkillVersionWithContextV2(ctx context.Context, request *UpdateSkillSpaceSkillVersionRequest) (int, string, error) {
	if request == nil {
		request = NewUpdateSkillSpaceSkillVersionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "UpdateSkillSpaceSkillVersion")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewUpdateSkillSpaceSkillVersionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemoveSkillFromSpaceRequest() (request *RemoveSkillFromSpaceRequest) {
	request = &RemoveSkillFromSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemoveSkillFromSpace")
	return
}

func NewRemoveSkillFromSpaceResponse() (response *RemoveSkillFromSpaceResponse) {
	response = &RemoveSkillFromSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemoveSkillFromSpace(request *RemoveSkillFromSpaceRequest) string {
	return c.RemoveSkillFromSpaceWithContext(context.Background(), request)
}

func (c *Client) RemoveSkillFromSpaceSend(request *RemoveSkillFromSpaceRequest) (*RemoveSkillFromSpaceResponse, error) {
	statusCode, msg, err := c.RemoveSkillFromSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemoveSkillFromSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemoveSkillFromSpaceWithContext(ctx context.Context, request *RemoveSkillFromSpaceRequest) string {
	if request == nil {
		request = NewRemoveSkillFromSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveSkillFromSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveSkillFromSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemoveSkillFromSpaceWithContextV2(ctx context.Context, request *RemoveSkillFromSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewRemoveSkillFromSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveSkillFromSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveSkillFromSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteSkillSpaceRequest() (request *DeleteSkillSpaceRequest) {
	request = &DeleteSkillSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillSpace")
	return
}

func NewDeleteSkillSpaceResponse() (response *DeleteSkillSpaceResponse) {
	response = &DeleteSkillSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteSkillSpace(request *DeleteSkillSpaceRequest) string {
	return c.DeleteSkillSpaceWithContext(context.Background(), request)
}

func (c *Client) DeleteSkillSpaceSend(request *DeleteSkillSpaceRequest) (*DeleteSkillSpaceResponse, error) {
	statusCode, msg, err := c.DeleteSkillSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteSkillSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteSkillSpaceWithContext(ctx context.Context, request *DeleteSkillSpaceRequest) string {
	if request == nil {
		request = NewDeleteSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSkillSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteSkillSpaceWithContextV2(ctx context.Context, request *DeleteSkillSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteSkillSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSkillSpaceRequest() (request *GetSkillSpaceRequest) {
	request = &GetSkillSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSkillSpace")
	return
}

func NewGetSkillSpaceResponse() (response *GetSkillSpaceResponse) {
	response = &GetSkillSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSkillSpace(request *GetSkillSpaceRequest) string {
	return c.GetSkillSpaceWithContext(context.Background(), request)
}

func (c *Client) GetSkillSpaceSend(request *GetSkillSpaceRequest) (*GetSkillSpaceResponse, error) {
	statusCode, msg, err := c.GetSkillSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSkillSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSkillSpaceWithContext(ctx context.Context, request *GetSkillSpaceRequest) string {
	if request == nil {
		request = NewGetSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetSkillSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSkillSpaceWithContextV2(ctx context.Context, request *GetSkillSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewGetSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetSkillSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateSkillSpaceRequest() (request *CreateSkillSpaceRequest) {
	request = &CreateSkillSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillSpace")
	return
}

func NewCreateSkillSpaceResponse() (response *CreateSkillSpaceResponse) {
	response = &CreateSkillSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateSkillSpace(request *CreateSkillSpaceRequest) string {
	return c.CreateSkillSpaceWithContext(context.Background(), request)
}

func (c *Client) CreateSkillSpaceSend(request *CreateSkillSpaceRequest) (*CreateSkillSpaceResponse, error) {
	statusCode, msg, err := c.CreateSkillSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateSkillSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateSkillSpaceWithContext(ctx context.Context, request *CreateSkillSpaceRequest) string {
	if request == nil {
		request = NewCreateSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateSkillSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateSkillSpaceWithContextV2(ctx context.Context, request *CreateSkillSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewCreateSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateSkillSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyResourcePoolRequest() (request *ModifyResourcePoolRequest) {
	request = &ModifyResourcePoolRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyResourcePool")
	return
}

func NewModifyResourcePoolResponse() (response *ModifyResourcePoolResponse) {
	response = &ModifyResourcePoolResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyResourcePool(request *ModifyResourcePoolRequest) string {
	return c.ModifyResourcePoolWithContext(context.Background(), request)
}

func (c *Client) ModifyResourcePoolSend(request *ModifyResourcePoolRequest) (*ModifyResourcePoolResponse, error) {
	statusCode, msg, err := c.ModifyResourcePoolWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyResourcePoolResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyResourcePoolWithContext(ctx context.Context, request *ModifyResourcePoolRequest) string {
	if request == nil {
		request = NewModifyResourcePoolRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyResourcePool")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyResourcePoolResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyResourcePoolWithContextV2(ctx context.Context, request *ModifyResourcePoolRequest) (int, string, error) {
	if request == nil {
		request = NewModifyResourcePoolRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyResourcePool")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyResourcePoolResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetSkillDownloadUrlRequest() (request *GetSkillDownloadUrlRequest) {
	request = &GetSkillDownloadUrlRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetSkillDownloadUrl")
	return
}

func NewGetSkillDownloadUrlResponse() (response *GetSkillDownloadUrlResponse) {
	response = &GetSkillDownloadUrlResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetSkillDownloadUrl(request *GetSkillDownloadUrlRequest) string {
	return c.GetSkillDownloadUrlWithContext(context.Background(), request)
}

func (c *Client) GetSkillDownloadUrlSend(request *GetSkillDownloadUrlRequest) (*GetSkillDownloadUrlResponse, error) {
	statusCode, msg, err := c.GetSkillDownloadUrlWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetSkillDownloadUrlResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetSkillDownloadUrlWithContext(ctx context.Context, request *GetSkillDownloadUrlRequest) string {
	if request == nil {
		request = NewGetSkillDownloadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillDownloadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillDownloadUrlResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetSkillDownloadUrlWithContextV2(ctx context.Context, request *GetSkillDownloadUrlRequest) (int, string, error) {
	if request == nil {
		request = NewGetSkillDownloadUrlRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetSkillDownloadUrl")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetSkillDownloadUrlResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeResourcePoolInstanceSpecsRequest() (request *DescribeResourcePoolInstanceSpecsRequest) {
	request = &DescribeResourcePoolInstanceSpecsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceSpecs")
	return
}

func NewDescribeResourcePoolInstanceSpecsResponse() (response *DescribeResourcePoolInstanceSpecsResponse) {
	response = &DescribeResourcePoolInstanceSpecsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeResourcePoolInstanceSpecs(request *DescribeResourcePoolInstanceSpecsRequest) string {
	return c.DescribeResourcePoolInstanceSpecsWithContext(context.Background(), request)
}

func (c *Client) DescribeResourcePoolInstanceSpecsSend(request *DescribeResourcePoolInstanceSpecsRequest) (*DescribeResourcePoolInstanceSpecsResponse, error) {
	statusCode, msg, err := c.DescribeResourcePoolInstanceSpecsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeResourcePoolInstanceSpecsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeResourcePoolInstanceSpecsWithContext(ctx context.Context, request *DescribeResourcePoolInstanceSpecsRequest) string {
	if request == nil {
		request = NewDescribeResourcePoolInstanceSpecsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceSpecs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstanceSpecsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeResourcePoolInstanceSpecsWithContextV2(ctx context.Context, request *DescribeResourcePoolInstanceSpecsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeResourcePoolInstanceSpecsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeResourcePoolInstanceSpecs")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeResourcePoolInstanceSpecsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddSkillsToSkillSpaceRequest() (request *AddSkillsToSkillSpaceRequest) {
	request = &AddSkillsToSkillSpaceRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddSkillsToSkillSpace")
	return
}

func NewAddSkillsToSkillSpaceResponse() (response *AddSkillsToSkillSpaceResponse) {
	response = &AddSkillsToSkillSpaceResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddSkillsToSkillSpace(request *AddSkillsToSkillSpaceRequest) string {
	return c.AddSkillsToSkillSpaceWithContext(context.Background(), request)
}

func (c *Client) AddSkillsToSkillSpaceSend(request *AddSkillsToSkillSpaceRequest) (*AddSkillsToSkillSpaceResponse, error) {
	statusCode, msg, err := c.AddSkillsToSkillSpaceWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddSkillsToSkillSpaceResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddSkillsToSkillSpaceWithContext(ctx context.Context, request *AddSkillsToSkillSpaceRequest) string {
	if request == nil {
		request = NewAddSkillsToSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddSkillsToSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewAddSkillsToSkillSpaceResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddSkillsToSkillSpaceWithContextV2(ctx context.Context, request *AddSkillsToSkillSpaceRequest) (int, string, error) {
	if request == nil {
		request = NewAddSkillsToSkillSpaceRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddSkillsToSkillSpace")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewAddSkillsToSkillSpaceResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeInferenceAndPodEventsRequest() (request *DescribeInferenceAndPodEventsRequest) {
	request = &DescribeInferenceAndPodEventsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceAndPodEvents")
	return
}

func NewDescribeInferenceAndPodEventsResponse() (response *DescribeInferenceAndPodEventsResponse) {
	response = &DescribeInferenceAndPodEventsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeInferenceAndPodEvents(request *DescribeInferenceAndPodEventsRequest) string {
	return c.DescribeInferenceAndPodEventsWithContext(context.Background(), request)
}

func (c *Client) DescribeInferenceAndPodEventsSend(request *DescribeInferenceAndPodEventsRequest) (*DescribeInferenceAndPodEventsResponse, error) {
	statusCode, msg, err := c.DescribeInferenceAndPodEventsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeInferenceAndPodEventsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeInferenceAndPodEventsWithContext(ctx context.Context, request *DescribeInferenceAndPodEventsRequest) string {
	if request == nil {
		request = NewDescribeInferenceAndPodEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceAndPodEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeInferenceAndPodEventsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeInferenceAndPodEventsWithContextV2(ctx context.Context, request *DescribeInferenceAndPodEventsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeInferenceAndPodEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeInferenceAndPodEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeInferenceAndPodEventsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTrainJobAndPodEventsRequest() (request *DescribeTrainJobAndPodEventsRequest) {
	request = &DescribeTrainJobAndPodEventsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobAndPodEvents")
	return
}

func NewDescribeTrainJobAndPodEventsResponse() (response *DescribeTrainJobAndPodEventsResponse) {
	response = &DescribeTrainJobAndPodEventsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTrainJobAndPodEvents(request *DescribeTrainJobAndPodEventsRequest) string {
	return c.DescribeTrainJobAndPodEventsWithContext(context.Background(), request)
}

func (c *Client) DescribeTrainJobAndPodEventsSend(request *DescribeTrainJobAndPodEventsRequest) (*DescribeTrainJobAndPodEventsResponse, error) {
	statusCode, msg, err := c.DescribeTrainJobAndPodEventsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTrainJobAndPodEventsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTrainJobAndPodEventsWithContext(ctx context.Context, request *DescribeTrainJobAndPodEventsRequest) string {
	if request == nil {
		request = NewDescribeTrainJobAndPodEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobAndPodEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeTrainJobAndPodEventsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTrainJobAndPodEventsWithContextV2(ctx context.Context, request *DescribeTrainJobAndPodEventsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTrainJobAndPodEventsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobAndPodEvents")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeTrainJobAndPodEventsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTerminateStopRecordsRequest() (request *DescribeTerminateStopRecordsRequest) {
	request = &DescribeTerminateStopRecordsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminateStopRecords")
	return
}

func NewDescribeTerminateStopRecordsResponse() (response *DescribeTerminateStopRecordsResponse) {
	response = &DescribeTerminateStopRecordsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTerminateStopRecords(request *DescribeTerminateStopRecordsRequest) string {
	return c.DescribeTerminateStopRecordsWithContext(context.Background(), request)
}

func (c *Client) DescribeTerminateStopRecordsSend(request *DescribeTerminateStopRecordsRequest) (*DescribeTerminateStopRecordsResponse, error) {
	statusCode, msg, err := c.DescribeTerminateStopRecordsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTerminateStopRecordsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTerminateStopRecordsWithContext(ctx context.Context, request *DescribeTerminateStopRecordsRequest) string {
	if request == nil {
		request = NewDescribeTerminateStopRecordsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminateStopRecords")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeTerminateStopRecordsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTerminateStopRecordsWithContextV2(ctx context.Context, request *DescribeTerminateStopRecordsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTerminateStopRecordsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTerminateStopRecords")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewDescribeTerminateStopRecordsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateAccessGroupRequest() (request *CreateAccessGroupRequest) {
	request = &CreateAccessGroupRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateAccessGroup")
	return
}

func NewCreateAccessGroupResponse() (response *CreateAccessGroupResponse) {
	response = &CreateAccessGroupResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateAccessGroup(request *CreateAccessGroupRequest) string {
	return c.CreateAccessGroupWithContext(context.Background(), request)
}

func (c *Client) CreateAccessGroupSend(request *CreateAccessGroupRequest) (*CreateAccessGroupResponse, error) {
	statusCode, msg, err := c.CreateAccessGroupWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateAccessGroupResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateAccessGroupWithContext(ctx context.Context, request *CreateAccessGroupRequest) string {
	if request == nil {
		request = NewCreateAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateAccessGroupResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateAccessGroupWithContextV2(ctx context.Context, request *CreateAccessGroupRequest) (int, string, error) {
	if request == nil {
		request = NewCreateAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateAccessGroupResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyAccessGroupRequest() (request *ModifyAccessGroupRequest) {
	request = &ModifyAccessGroupRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroup")
	return
}

func NewModifyAccessGroupResponse() (response *ModifyAccessGroupResponse) {
	response = &ModifyAccessGroupResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyAccessGroup(request *ModifyAccessGroupRequest) string {
	return c.ModifyAccessGroupWithContext(context.Background(), request)
}

func (c *Client) ModifyAccessGroupSend(request *ModifyAccessGroupRequest) (*ModifyAccessGroupResponse, error) {
	statusCode, msg, err := c.ModifyAccessGroupWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyAccessGroupResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyAccessGroupWithContext(ctx context.Context, request *ModifyAccessGroupRequest) string {
	if request == nil {
		request = NewModifyAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyAccessGroupResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyAccessGroupWithContextV2(ctx context.Context, request *ModifyAccessGroupRequest) (int, string, error) {
	if request == nil {
		request = NewModifyAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyAccessGroupResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeAccessGroupsRequest() (request *DescribeAccessGroupsRequest) {
	request = &DescribeAccessGroupsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroups")
	return
}

func NewDescribeAccessGroupsResponse() (response *DescribeAccessGroupsResponse) {
	response = &DescribeAccessGroupsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeAccessGroups(request *DescribeAccessGroupsRequest) string {
	return c.DescribeAccessGroupsWithContext(context.Background(), request)
}

func (c *Client) DescribeAccessGroupsSend(request *DescribeAccessGroupsRequest) (*DescribeAccessGroupsResponse, error) {
	statusCode, msg, err := c.DescribeAccessGroupsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeAccessGroupsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeAccessGroupsWithContext(ctx context.Context, request *DescribeAccessGroupsRequest) string {
	if request == nil {
		request = NewDescribeAccessGroupsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroups")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeAccessGroupsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeAccessGroupsWithContextV2(ctx context.Context, request *DescribeAccessGroupsRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeAccessGroupsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroups")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeAccessGroupsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeAccessGroupAssociatedPermissionRequest() (request *DescribeAccessGroupAssociatedPermissionRequest) {
	request = &DescribeAccessGroupAssociatedPermissionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroupAssociatedPermission")
	return
}

func NewDescribeAccessGroupAssociatedPermissionResponse() (response *DescribeAccessGroupAssociatedPermissionResponse) {
	response = &DescribeAccessGroupAssociatedPermissionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeAccessGroupAssociatedPermission(request *DescribeAccessGroupAssociatedPermissionRequest) string {
	return c.DescribeAccessGroupAssociatedPermissionWithContext(context.Background(), request)
}

func (c *Client) DescribeAccessGroupAssociatedPermissionSend(request *DescribeAccessGroupAssociatedPermissionRequest) (*DescribeAccessGroupAssociatedPermissionResponse, error) {
	statusCode, msg, err := c.DescribeAccessGroupAssociatedPermissionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeAccessGroupAssociatedPermissionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeAccessGroupAssociatedPermissionWithContext(ctx context.Context, request *DescribeAccessGroupAssociatedPermissionRequest) string {
	if request == nil {
		request = NewDescribeAccessGroupAssociatedPermissionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroupAssociatedPermission")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeAccessGroupAssociatedPermissionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeAccessGroupAssociatedPermissionWithContextV2(ctx context.Context, request *DescribeAccessGroupAssociatedPermissionRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeAccessGroupAssociatedPermissionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeAccessGroupAssociatedPermission")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeAccessGroupAssociatedPermissionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteAccessGroupRequest() (request *DeleteAccessGroupRequest) {
	request = &DeleteAccessGroupRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroup")
	return
}

func NewDeleteAccessGroupResponse() (response *DeleteAccessGroupResponse) {
	response = &DeleteAccessGroupResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteAccessGroup(request *DeleteAccessGroupRequest) string {
	return c.DeleteAccessGroupWithContext(context.Background(), request)
}

func (c *Client) DeleteAccessGroupSend(request *DeleteAccessGroupRequest) (*DeleteAccessGroupResponse, error) {
	statusCode, msg, err := c.DeleteAccessGroupWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteAccessGroupResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteAccessGroupWithContext(ctx context.Context, request *DeleteAccessGroupRequest) string {
	if request == nil {
		request = NewDeleteAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAccessGroupResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteAccessGroupWithContextV2(ctx context.Context, request *DeleteAccessGroupRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteAccessGroupRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroup")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAccessGroupResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddAccessGroupMembersRequest() (request *AddAccessGroupMembersRequest) {
	request = &AddAccessGroupMembersRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddAccessGroupMembers")
	return
}

func NewAddAccessGroupMembersResponse() (response *AddAccessGroupMembersResponse) {
	response = &AddAccessGroupMembersResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddAccessGroupMembers(request *AddAccessGroupMembersRequest) string {
	return c.AddAccessGroupMembersWithContext(context.Background(), request)
}

func (c *Client) AddAccessGroupMembersSend(request *AddAccessGroupMembersRequest) (*AddAccessGroupMembersResponse, error) {
	statusCode, msg, err := c.AddAccessGroupMembersWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddAccessGroupMembersResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddAccessGroupMembersWithContext(ctx context.Context, request *AddAccessGroupMembersRequest) string {
	if request == nil {
		request = NewAddAccessGroupMembersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddAccessGroupMembers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddAccessGroupMembersResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddAccessGroupMembersWithContextV2(ctx context.Context, request *AddAccessGroupMembersRequest) (int, string, error) {
	if request == nil {
		request = NewAddAccessGroupMembersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddAccessGroupMembers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddAccessGroupMembersResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemoveAccessGroupMembersRequest() (request *RemoveAccessGroupMembersRequest) {
	request = &RemoveAccessGroupMembersRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemoveAccessGroupMembers")
	return
}

func NewRemoveAccessGroupMembersResponse() (response *RemoveAccessGroupMembersResponse) {
	response = &RemoveAccessGroupMembersResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemoveAccessGroupMembers(request *RemoveAccessGroupMembersRequest) string {
	return c.RemoveAccessGroupMembersWithContext(context.Background(), request)
}

func (c *Client) RemoveAccessGroupMembersSend(request *RemoveAccessGroupMembersRequest) (*RemoveAccessGroupMembersResponse, error) {
	statusCode, msg, err := c.RemoveAccessGroupMembersWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemoveAccessGroupMembersResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemoveAccessGroupMembersWithContext(ctx context.Context, request *RemoveAccessGroupMembersRequest) string {
	if request == nil {
		request = NewRemoveAccessGroupMembersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveAccessGroupMembers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveAccessGroupMembersResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemoveAccessGroupMembersWithContextV2(ctx context.Context, request *RemoveAccessGroupMembersRequest) (int, string, error) {
	if request == nil {
		request = NewRemoveAccessGroupMembersRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveAccessGroupMembers")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveAccessGroupMembersResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyAccessGroupMemberRoleRequest() (request *ModifyAccessGroupMemberRoleRequest) {
	request = &ModifyAccessGroupMemberRoleRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroupMemberRole")
	return
}

func NewModifyAccessGroupMemberRoleResponse() (response *ModifyAccessGroupMemberRoleResponse) {
	response = &ModifyAccessGroupMemberRoleResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyAccessGroupMemberRole(request *ModifyAccessGroupMemberRoleRequest) string {
	return c.ModifyAccessGroupMemberRoleWithContext(context.Background(), request)
}

func (c *Client) ModifyAccessGroupMemberRoleSend(request *ModifyAccessGroupMemberRoleRequest) (*ModifyAccessGroupMemberRoleResponse, error) {
	statusCode, msg, err := c.ModifyAccessGroupMemberRoleWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyAccessGroupMemberRoleResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyAccessGroupMemberRoleWithContext(ctx context.Context, request *ModifyAccessGroupMemberRoleRequest) string {
	if request == nil {
		request = NewModifyAccessGroupMemberRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroupMemberRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyAccessGroupMemberRoleResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyAccessGroupMemberRoleWithContextV2(ctx context.Context, request *ModifyAccessGroupMemberRoleRequest) (int, string, error) {
	if request == nil {
		request = NewModifyAccessGroupMemberRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyAccessGroupMemberRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyAccessGroupMemberRoleResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteAccessGroupAssociatedPermissionRequest() (request *DeleteAccessGroupAssociatedPermissionRequest) {
	request = &DeleteAccessGroupAssociatedPermissionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroupAssociatedPermission")
	return
}

func NewDeleteAccessGroupAssociatedPermissionResponse() (response *DeleteAccessGroupAssociatedPermissionResponse) {
	response = &DeleteAccessGroupAssociatedPermissionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteAccessGroupAssociatedPermission(request *DeleteAccessGroupAssociatedPermissionRequest) string {
	return c.DeleteAccessGroupAssociatedPermissionWithContext(context.Background(), request)
}

func (c *Client) DeleteAccessGroupAssociatedPermissionSend(request *DeleteAccessGroupAssociatedPermissionRequest) (*DeleteAccessGroupAssociatedPermissionResponse, error) {
	statusCode, msg, err := c.DeleteAccessGroupAssociatedPermissionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteAccessGroupAssociatedPermissionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteAccessGroupAssociatedPermissionWithContext(ctx context.Context, request *DeleteAccessGroupAssociatedPermissionRequest) string {
	if request == nil {
		request = NewDeleteAccessGroupAssociatedPermissionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroupAssociatedPermission")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAccessGroupAssociatedPermissionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteAccessGroupAssociatedPermissionWithContextV2(ctx context.Context, request *DeleteAccessGroupAssociatedPermissionRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteAccessGroupAssociatedPermissionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteAccessGroupAssociatedPermission")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteAccessGroupAssociatedPermissionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetAccountBillRulesRequest() (request *GetAccountBillRulesRequest) {
	request = &GetAccountBillRulesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetAccountBillRules")
	return
}

func NewGetAccountBillRulesResponse() (response *GetAccountBillRulesResponse) {
	response = &GetAccountBillRulesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetAccountBillRules(request *GetAccountBillRulesRequest) string {
	return c.GetAccountBillRulesWithContext(context.Background(), request)
}

func (c *Client) GetAccountBillRulesSend(request *GetAccountBillRulesRequest) (*GetAccountBillRulesResponse, error) {
	statusCode, msg, err := c.GetAccountBillRulesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetAccountBillRulesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetAccountBillRulesWithContext(ctx context.Context, request *GetAccountBillRulesRequest) string {
	if request == nil {
		request = NewGetAccountBillRulesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetAccountBillRules")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetAccountBillRulesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetAccountBillRulesWithContextV2(ctx context.Context, request *GetAccountBillRulesRequest) (int, string, error) {
	if request == nil {
		request = NewGetAccountBillRulesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetAccountBillRules")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewGetAccountBillRulesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewResumeRunRequest() (request *ResumeRunRequest) {
	request = &ResumeRunRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ResumeRun")
	return
}

func NewResumeRunResponse() (response *ResumeRunResponse) {
	response = &ResumeRunResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ResumeRun(request *ResumeRunRequest) string {
	return c.ResumeRunWithContext(context.Background(), request)
}

func (c *Client) ResumeRunSend(request *ResumeRunRequest) (*ResumeRunResponse, error) {
	statusCode, msg, err := c.ResumeRunWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ResumeRunResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ResumeRunWithContext(ctx context.Context, request *ResumeRunRequest) string {
	if request == nil {
		request = NewResumeRunRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ResumeRun")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewResumeRunResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ResumeRunWithContextV2(ctx context.Context, request *ResumeRunRequest) (int, string, error) {
	if request == nil {
		request = NewResumeRunRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ResumeRun")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewResumeRunResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListSessionMessagesRequest() (request *ListSessionMessagesRequest) {
	request = &ListSessionMessagesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListSessionMessages")
	return
}

func NewListSessionMessagesResponse() (response *ListSessionMessagesResponse) {
	response = &ListSessionMessagesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListSessionMessages(request *ListSessionMessagesRequest) string {
	return c.ListSessionMessagesWithContext(context.Background(), request)
}

func (c *Client) ListSessionMessagesSend(request *ListSessionMessagesRequest) (*ListSessionMessagesResponse, error) {
	statusCode, msg, err := c.ListSessionMessagesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListSessionMessagesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListSessionMessagesWithContext(ctx context.Context, request *ListSessionMessagesRequest) string {
	if request == nil {
		request = NewListSessionMessagesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSessionMessages")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSessionMessagesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListSessionMessagesWithContextV2(ctx context.Context, request *ListSessionMessagesRequest) (int, string, error) {
	if request == nil {
		request = NewListSessionMessagesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListSessionMessages")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewListSessionMessagesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCancelRunRequest() (request *CancelRunRequest) {
	request = &CancelRunRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CancelRun")
	return
}

func NewCancelRunResponse() (response *CancelRunResponse) {
	response = &CancelRunResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CancelRun(request *CancelRunRequest) string {
	return c.CancelRunWithContext(context.Background(), request)
}

func (c *Client) CancelRunSend(request *CancelRunRequest) (*CancelRunResponse, error) {
	statusCode, msg, err := c.CancelRunWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CancelRunResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CancelRunWithContext(ctx context.Context, request *CancelRunRequest) string {
	if request == nil {
		request = NewCancelRunRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CancelRun")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCancelRunResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CancelRunWithContextV2(ctx context.Context, request *CancelRunRequest) (int, string, error) {
	if request == nil {
		request = NewCancelRunRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CancelRun")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCancelRunResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateUsageDownloadTaskRequest() (request *CreateUsageDownloadTaskRequest) {
	request = &CreateUsageDownloadTaskRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateUsageDownloadTask")
	return
}

func NewCreateUsageDownloadTaskResponse() (response *CreateUsageDownloadTaskResponse) {
	response = &CreateUsageDownloadTaskResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateUsageDownloadTask(request *CreateUsageDownloadTaskRequest) string {
	return c.CreateUsageDownloadTaskWithContext(context.Background(), request)
}

func (c *Client) CreateUsageDownloadTaskSend(request *CreateUsageDownloadTaskRequest) (*CreateUsageDownloadTaskResponse, error) {
	statusCode, msg, err := c.CreateUsageDownloadTaskWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateUsageDownloadTaskResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateUsageDownloadTaskWithContext(ctx context.Context, request *CreateUsageDownloadTaskRequest) string {
	if request == nil {
		request = NewCreateUsageDownloadTaskRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateUsageDownloadTask")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateUsageDownloadTaskResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateUsageDownloadTaskWithContextV2(ctx context.Context, request *CreateUsageDownloadTaskRequest) (int, string, error) {
	if request == nil {
		request = NewCreateUsageDownloadTaskRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateUsageDownloadTask")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewCreateUsageDownloadTaskResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetUsageDownloadTaskRequest() (request *GetUsageDownloadTaskRequest) {
	request = &GetUsageDownloadTaskRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetUsageDownloadTask")
	return
}

func NewGetUsageDownloadTaskResponse() (response *GetUsageDownloadTaskResponse) {
	response = &GetUsageDownloadTaskResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetUsageDownloadTask(request *GetUsageDownloadTaskRequest) string {
	return c.GetUsageDownloadTaskWithContext(context.Background(), request)
}

func (c *Client) GetUsageDownloadTaskSend(request *GetUsageDownloadTaskRequest) (*GetUsageDownloadTaskResponse, error) {
	statusCode, msg, err := c.GetUsageDownloadTaskWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetUsageDownloadTaskResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetUsageDownloadTaskWithContext(ctx context.Context, request *GetUsageDownloadTaskRequest) string {
	if request == nil {
		request = NewGetUsageDownloadTaskRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetUsageDownloadTask")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetUsageDownloadTaskResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetUsageDownloadTaskWithContextV2(ctx context.Context, request *GetUsageDownloadTaskRequest) (int, string, error) {
	if request == nil {
		request = NewGetUsageDownloadTaskRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetUsageDownloadTask")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetUsageDownloadTaskResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddStorageConfigAccessRequest() (request *AddStorageConfigAccessRequest) {
	request = &AddStorageConfigAccessRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddStorageConfigAccess")
	return
}

func NewAddStorageConfigAccessResponse() (response *AddStorageConfigAccessResponse) {
	response = &AddStorageConfigAccessResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddStorageConfigAccess(request *AddStorageConfigAccessRequest) string {
	return c.AddStorageConfigAccessWithContext(context.Background(), request)
}

func (c *Client) AddStorageConfigAccessSend(request *AddStorageConfigAccessRequest) (*AddStorageConfigAccessResponse, error) {
	statusCode, msg, err := c.AddStorageConfigAccessWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddStorageConfigAccessResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddStorageConfigAccessWithContext(ctx context.Context, request *AddStorageConfigAccessRequest) string {
	if request == nil {
		request = NewAddStorageConfigAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddStorageConfigAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddStorageConfigAccessResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddStorageConfigAccessWithContextV2(ctx context.Context, request *AddStorageConfigAccessRequest) (int, string, error) {
	if request == nil {
		request = NewAddStorageConfigAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddStorageConfigAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddStorageConfigAccessResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyStorageConfigAccessRoleRequest() (request *ModifyStorageConfigAccessRoleRequest) {
	request = &ModifyStorageConfigAccessRoleRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfigAccessRole")
	return
}

func NewModifyStorageConfigAccessRoleResponse() (response *ModifyStorageConfigAccessRoleResponse) {
	response = &ModifyStorageConfigAccessRoleResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyStorageConfigAccessRole(request *ModifyStorageConfigAccessRoleRequest) string {
	return c.ModifyStorageConfigAccessRoleWithContext(context.Background(), request)
}

func (c *Client) ModifyStorageConfigAccessRoleSend(request *ModifyStorageConfigAccessRoleRequest) (*ModifyStorageConfigAccessRoleResponse, error) {
	statusCode, msg, err := c.ModifyStorageConfigAccessRoleWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyStorageConfigAccessRoleResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyStorageConfigAccessRoleWithContext(ctx context.Context, request *ModifyStorageConfigAccessRoleRequest) string {
	if request == nil {
		request = NewModifyStorageConfigAccessRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfigAccessRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyStorageConfigAccessRoleResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyStorageConfigAccessRoleWithContextV2(ctx context.Context, request *ModifyStorageConfigAccessRoleRequest) (int, string, error) {
	if request == nil {
		request = NewModifyStorageConfigAccessRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyStorageConfigAccessRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyStorageConfigAccessRoleResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemoveStorageConfigAccessRequest() (request *RemoveStorageConfigAccessRequest) {
	request = &RemoveStorageConfigAccessRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemoveStorageConfigAccess")
	return
}

func NewRemoveStorageConfigAccessResponse() (response *RemoveStorageConfigAccessResponse) {
	response = &RemoveStorageConfigAccessResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemoveStorageConfigAccess(request *RemoveStorageConfigAccessRequest) string {
	return c.RemoveStorageConfigAccessWithContext(context.Background(), request)
}

func (c *Client) RemoveStorageConfigAccessSend(request *RemoveStorageConfigAccessRequest) (*RemoveStorageConfigAccessResponse, error) {
	statusCode, msg, err := c.RemoveStorageConfigAccessWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemoveStorageConfigAccessResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemoveStorageConfigAccessWithContext(ctx context.Context, request *RemoveStorageConfigAccessRequest) string {
	if request == nil {
		request = NewRemoveStorageConfigAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveStorageConfigAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveStorageConfigAccessResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemoveStorageConfigAccessWithContextV2(ctx context.Context, request *RemoveStorageConfigAccessRequest) (int, string, error) {
	if request == nil {
		request = NewRemoveStorageConfigAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveStorageConfigAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveStorageConfigAccessResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCheckKlogServiceStatusRequest() (request *CheckKlogServiceStatusRequest) {
	request = &CheckKlogServiceStatusRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CheckKlogServiceStatus")
	return
}

func NewCheckKlogServiceStatusResponse() (response *CheckKlogServiceStatusResponse) {
	response = &CheckKlogServiceStatusResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CheckKlogServiceStatus(request *CheckKlogServiceStatusRequest) string {
	return c.CheckKlogServiceStatusWithContext(context.Background(), request)
}

func (c *Client) CheckKlogServiceStatusSend(request *CheckKlogServiceStatusRequest) (*CheckKlogServiceStatusResponse, error) {
	statusCode, msg, err := c.CheckKlogServiceStatusWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CheckKlogServiceStatusResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CheckKlogServiceStatusWithContext(ctx context.Context, request *CheckKlogServiceStatusRequest) string {
	if request == nil {
		request = NewCheckKlogServiceStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CheckKlogServiceStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCheckKlogServiceStatusResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CheckKlogServiceStatusWithContextV2(ctx context.Context, request *CheckKlogServiceStatusRequest) (int, string, error) {
	if request == nil {
		request = NewCheckKlogServiceStatusRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CheckKlogServiceStatus")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCheckKlogServiceStatusResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewCreateLogPoolConfigRequest() (request *CreateLogPoolConfigRequest) {
	request = &CreateLogPoolConfigRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "CreateLogPoolConfig")
	return
}

func NewCreateLogPoolConfigResponse() (response *CreateLogPoolConfigResponse) {
	response = &CreateLogPoolConfigResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) CreateLogPoolConfig(request *CreateLogPoolConfigRequest) string {
	return c.CreateLogPoolConfigWithContext(context.Background(), request)
}

func (c *Client) CreateLogPoolConfigSend(request *CreateLogPoolConfigRequest) (*CreateLogPoolConfigResponse, error) {
	statusCode, msg, err := c.CreateLogPoolConfigWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct CreateLogPoolConfigResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) CreateLogPoolConfigWithContext(ctx context.Context, request *CreateLogPoolConfigRequest) string {
	if request == nil {
		request = NewCreateLogPoolConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateLogPoolConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateLogPoolConfigResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) CreateLogPoolConfigWithContextV2(ctx context.Context, request *CreateLogPoolConfigRequest) (int, string, error) {
	if request == nil {
		request = NewCreateLogPoolConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "CreateLogPoolConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewCreateLogPoolConfigResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDeleteLogPoolConfigRequest() (request *DeleteLogPoolConfigRequest) {
	request = &DeleteLogPoolConfigRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DeleteLogPoolConfig")
	return
}

func NewDeleteLogPoolConfigResponse() (response *DeleteLogPoolConfigResponse) {
	response = &DeleteLogPoolConfigResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DeleteLogPoolConfig(request *DeleteLogPoolConfigRequest) string {
	return c.DeleteLogPoolConfigWithContext(context.Background(), request)
}

func (c *Client) DeleteLogPoolConfigSend(request *DeleteLogPoolConfigRequest) (*DeleteLogPoolConfigResponse, error) {
	statusCode, msg, err := c.DeleteLogPoolConfigWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DeleteLogPoolConfigResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DeleteLogPoolConfigWithContext(ctx context.Context, request *DeleteLogPoolConfigRequest) string {
	if request == nil {
		request = NewDeleteLogPoolConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteLogPoolConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteLogPoolConfigResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DeleteLogPoolConfigWithContextV2(ctx context.Context, request *DeleteLogPoolConfigRequest) (int, string, error) {
	if request == nil {
		request = NewDeleteLogPoolConfigRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DeleteLogPoolConfig")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDeleteLogPoolConfigResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewAddImageAccessRequest() (request *AddImageAccessRequest) {
	request = &AddImageAccessRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "AddImageAccess")
	return
}

func NewAddImageAccessResponse() (response *AddImageAccessResponse) {
	response = &AddImageAccessResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) AddImageAccess(request *AddImageAccessRequest) string {
	return c.AddImageAccessWithContext(context.Background(), request)
}

func (c *Client) AddImageAccessSend(request *AddImageAccessRequest) (*AddImageAccessResponse, error) {
	statusCode, msg, err := c.AddImageAccessWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct AddImageAccessResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) AddImageAccessWithContext(ctx context.Context, request *AddImageAccessRequest) string {
	if request == nil {
		request = NewAddImageAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddImageAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddImageAccessResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) AddImageAccessWithContextV2(ctx context.Context, request *AddImageAccessRequest) (int, string, error) {
	if request == nil {
		request = NewAddImageAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "AddImageAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewAddImageAccessResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewModifyImageAccessRoleRequest() (request *ModifyImageAccessRoleRequest) {
	request = &ModifyImageAccessRoleRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ModifyImageAccessRole")
	return
}

func NewModifyImageAccessRoleResponse() (response *ModifyImageAccessRoleResponse) {
	response = &ModifyImageAccessRoleResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ModifyImageAccessRole(request *ModifyImageAccessRoleRequest) string {
	return c.ModifyImageAccessRoleWithContext(context.Background(), request)
}

func (c *Client) ModifyImageAccessRoleSend(request *ModifyImageAccessRoleRequest) (*ModifyImageAccessRoleResponse, error) {
	statusCode, msg, err := c.ModifyImageAccessRoleWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ModifyImageAccessRoleResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ModifyImageAccessRoleWithContext(ctx context.Context, request *ModifyImageAccessRoleRequest) string {
	if request == nil {
		request = NewModifyImageAccessRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyImageAccessRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyImageAccessRoleResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ModifyImageAccessRoleWithContextV2(ctx context.Context, request *ModifyImageAccessRoleRequest) (int, string, error) {
	if request == nil {
		request = NewModifyImageAccessRoleRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ModifyImageAccessRole")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewModifyImageAccessRoleResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemoveImageAccessRequest() (request *RemoveImageAccessRequest) {
	request = &RemoveImageAccessRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemoveImageAccess")
	return
}

func NewRemoveImageAccessResponse() (response *RemoveImageAccessResponse) {
	response = &RemoveImageAccessResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemoveImageAccess(request *RemoveImageAccessRequest) string {
	return c.RemoveImageAccessWithContext(context.Background(), request)
}

func (c *Client) RemoveImageAccessSend(request *RemoveImageAccessRequest) (*RemoveImageAccessResponse, error) {
	statusCode, msg, err := c.RemoveImageAccessWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemoveImageAccessResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemoveImageAccessWithContext(ctx context.Context, request *RemoveImageAccessRequest) string {
	if request == nil {
		request = NewRemoveImageAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveImageAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveImageAccessResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemoveImageAccessWithContextV2(ctx context.Context, request *RemoveImageAccessRequest) (int, string, error) {
	if request == nil {
		request = NewRemoveImageAccessRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemoveImageAccess")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemoveImageAccessResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewRemovePhysicalQueueInstancesRequest() (request *RemovePhysicalQueueInstancesRequest) {
	request = &RemovePhysicalQueueInstancesRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "RemovePhysicalQueueInstances")
	return
}

func NewRemovePhysicalQueueInstancesResponse() (response *RemovePhysicalQueueInstancesResponse) {
	response = &RemovePhysicalQueueInstancesResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) RemovePhysicalQueueInstances(request *RemovePhysicalQueueInstancesRequest) string {
	return c.RemovePhysicalQueueInstancesWithContext(context.Background(), request)
}

func (c *Client) RemovePhysicalQueueInstancesSend(request *RemovePhysicalQueueInstancesRequest) (*RemovePhysicalQueueInstancesResponse, error) {
	statusCode, msg, err := c.RemovePhysicalQueueInstancesWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct RemovePhysicalQueueInstancesResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) RemovePhysicalQueueInstancesWithContext(ctx context.Context, request *RemovePhysicalQueueInstancesRequest) string {
	if request == nil {
		request = NewRemovePhysicalQueueInstancesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemovePhysicalQueueInstances")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemovePhysicalQueueInstancesResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) RemovePhysicalQueueInstancesWithContextV2(ctx context.Context, request *RemovePhysicalQueueInstancesRequest) (int, string, error) {
	if request == nil {
		request = NewRemovePhysicalQueueInstancesRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "RemovePhysicalQueueInstances")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewRemovePhysicalQueueInstancesResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeNotebookTimeLineRequest() (request *DescribeNotebookTimeLineRequest) {
	request = &DescribeNotebookTimeLineRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookTimeLine")
	return
}

func NewDescribeNotebookTimeLineResponse() (response *DescribeNotebookTimeLineResponse) {
	response = &DescribeNotebookTimeLineResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeNotebookTimeLine(request *DescribeNotebookTimeLineRequest) string {
	return c.DescribeNotebookTimeLineWithContext(context.Background(), request)
}

func (c *Client) DescribeNotebookTimeLineSend(request *DescribeNotebookTimeLineRequest) (*DescribeNotebookTimeLineResponse, error) {
	statusCode, msg, err := c.DescribeNotebookTimeLineWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeNotebookTimeLineResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeNotebookTimeLineWithContext(ctx context.Context, request *DescribeNotebookTimeLineRequest) string {
	if request == nil {
		request = NewDescribeNotebookTimeLineRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookTimeLine")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookTimeLineResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeNotebookTimeLineWithContextV2(ctx context.Context, request *DescribeNotebookTimeLineRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeNotebookTimeLineRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeNotebookTimeLine")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeNotebookTimeLineResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewDescribeTrainJobTimeLineRequest() (request *DescribeTrainJobTimeLineRequest) {
	request = &DescribeTrainJobTimeLineRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobTimeLine")
	return
}

func NewDescribeTrainJobTimeLineResponse() (response *DescribeTrainJobTimeLineResponse) {
	response = &DescribeTrainJobTimeLineResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) DescribeTrainJobTimeLine(request *DescribeTrainJobTimeLineRequest) string {
	return c.DescribeTrainJobTimeLineWithContext(context.Background(), request)
}

func (c *Client) DescribeTrainJobTimeLineSend(request *DescribeTrainJobTimeLineRequest) (*DescribeTrainJobTimeLineResponse, error) {
	statusCode, msg, err := c.DescribeTrainJobTimeLineWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct DescribeTrainJobTimeLineResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) DescribeTrainJobTimeLineWithContext(ctx context.Context, request *DescribeTrainJobTimeLineRequest) string {
	if request == nil {
		request = NewDescribeTrainJobTimeLineRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobTimeLine")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobTimeLineResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) DescribeTrainJobTimeLineWithContextV2(ctx context.Context, request *DescribeTrainJobTimeLineRequest) (int, string, error) {
	if request == nil {
		request = NewDescribeTrainJobTimeLineRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "DescribeTrainJobTimeLine")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewDescribeTrainJobTimeLineResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetComponentObservabilityOverviewRequest() (request *GetComponentObservabilityOverviewRequest) {
	request = &GetComponentObservabilityOverviewRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetComponentObservabilityOverview")
	return
}

func NewGetComponentObservabilityOverviewResponse() (response *GetComponentObservabilityOverviewResponse) {
	response = &GetComponentObservabilityOverviewResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetComponentObservabilityOverview(request *GetComponentObservabilityOverviewRequest) string {
	return c.GetComponentObservabilityOverviewWithContext(context.Background(), request)
}

func (c *Client) GetComponentObservabilityOverviewSend(request *GetComponentObservabilityOverviewRequest) (*GetComponentObservabilityOverviewResponse, error) {
	statusCode, msg, err := c.GetComponentObservabilityOverviewWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetComponentObservabilityOverviewResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetComponentObservabilityOverviewWithContext(ctx context.Context, request *GetComponentObservabilityOverviewRequest) string {
	if request == nil {
		request = NewGetComponentObservabilityOverviewRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetComponentObservabilityOverview")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetComponentObservabilityOverviewResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetComponentObservabilityOverviewWithContextV2(ctx context.Context, request *GetComponentObservabilityOverviewRequest) (int, string, error) {
	if request == nil {
		request = NewGetComponentObservabilityOverviewRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetComponentObservabilityOverview")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetComponentObservabilityOverviewResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewListComponentStatsRequest() (request *ListComponentStatsRequest) {
	request = &ListComponentStatsRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "ListComponentStats")
	return
}

func NewListComponentStatsResponse() (response *ListComponentStatsResponse) {
	response = &ListComponentStatsResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) ListComponentStats(request *ListComponentStatsRequest) string {
	return c.ListComponentStatsWithContext(context.Background(), request)
}

func (c *Client) ListComponentStatsSend(request *ListComponentStatsRequest) (*ListComponentStatsResponse, error) {
	statusCode, msg, err := c.ListComponentStatsWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct ListComponentStatsResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) ListComponentStatsWithContext(ctx context.Context, request *ListComponentStatsRequest) string {
	if request == nil {
		request = NewListComponentStatsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListComponentStats")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListComponentStatsResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) ListComponentStatsWithContextV2(ctx context.Context, request *ListComponentStatsRequest) (int, string, error) {
	if request == nil {
		request = NewListComponentStatsRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "ListComponentStats")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewListComponentStatsResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewBatchModifyQueueUserQuotaRequest() (request *BatchModifyQueueUserQuotaRequest) {
	request = &BatchModifyQueueUserQuotaRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyQueueUserQuota")
	return
}

func NewBatchModifyQueueUserQuotaResponse() (response *BatchModifyQueueUserQuotaResponse) {
	response = &BatchModifyQueueUserQuotaResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) BatchModifyQueueUserQuota(request *BatchModifyQueueUserQuotaRequest) string {
	return c.BatchModifyQueueUserQuotaWithContext(context.Background(), request)
}

func (c *Client) BatchModifyQueueUserQuotaSend(request *BatchModifyQueueUserQuotaRequest) (*BatchModifyQueueUserQuotaResponse, error) {
	statusCode, msg, err := c.BatchModifyQueueUserQuotaWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct BatchModifyQueueUserQuotaResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) BatchModifyQueueUserQuotaWithContext(ctx context.Context, request *BatchModifyQueueUserQuotaRequest) string {
	if request == nil {
		request = NewBatchModifyQueueUserQuotaRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyQueueUserQuota")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchModifyQueueUserQuotaResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) BatchModifyQueueUserQuotaWithContextV2(ctx context.Context, request *BatchModifyQueueUserQuotaRequest) (int, string, error) {
	if request == nil {
		request = NewBatchModifyQueueUserQuotaRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "BatchModifyQueueUserQuota")
	}
	request.SetContext(ctx)
	request.SetContentType("application/json")

	response := NewBatchModifyQueueUserQuotaResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
func NewGetKsxcConnectionRequest() (request *GetKsxcConnectionRequest) {
	request = &GetKsxcConnectionRequest{
		BaseRequest: &ksyunhttp.BaseRequest{},
	}
	request.Init().WithApiInfo("aicp", APIVersion, "GetKsxcConnection")
	return
}

func NewGetKsxcConnectionResponse() (response *GetKsxcConnectionResponse) {
	response = &GetKsxcConnectionResponse{
		BaseResponse: &ksyunhttp.BaseResponse{},
	}
	return
}

func (c *Client) GetKsxcConnection(request *GetKsxcConnectionRequest) string {
	return c.GetKsxcConnectionWithContext(context.Background(), request)
}

func (c *Client) GetKsxcConnectionSend(request *GetKsxcConnectionRequest) (*GetKsxcConnectionResponse, error) {
	statusCode, msg, err := c.GetKsxcConnectionWithContextV2(context.Background(), request)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:0 Err:%s] Request failed", err)
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:Request failed] %s", statusCode, msg)
	}

	if msg == "" {
		return nil, nil
	}

	var respStruct GetKsxcConnectionResponse
	err = respStruct.FromJsonString(msg)
	if err != nil {
		return nil, fmt.Errorf("[KsyunSDKError] [HttpCode:%d Err:%s] %s", statusCode, err.Error(), msg)
	}
	return &respStruct, nil
}

func (c *Client) GetKsxcConnectionWithContext(ctx context.Context, request *GetKsxcConnectionRequest) string {
	if request == nil {
		request = NewGetKsxcConnectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetKsxcConnection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetKsxcConnectionResponse()
	err, msg := c.Send(request, response)
	if err != nil {
		return fmt.Sprintf("%+v\n", err)
	}
	return msg
}

func (c *Client) GetKsxcConnectionWithContextV2(ctx context.Context, request *GetKsxcConnectionRequest) (int, string, error) {
	if request == nil {
		request = NewGetKsxcConnectionRequest()
	}
	// 兼容字面量创建的 request，检查 BaseRequest 是否已初始化
	if request.BaseRequest == nil {
		request.BaseRequest = &ksyunhttp.BaseRequest{}
		request.Init().WithApiInfo("aicp", APIVersion, "GetKsxcConnection")
	}
	request.SetContext(ctx)
	request.SetContentType("application/x-www-form-urlencoded")

	response := NewGetKsxcConnectionResponse()
	statusCode, msg, err := c.SendV2(request, response)
	if err != nil {
		return statusCode, "", err
	}
	return statusCode, msg, nil
}
