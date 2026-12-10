package v20240612

import (
	"encoding/json"
	ksyunhttp "github.com/kingsoftcloud/sdk-go/v2/ksyun/common/http"
)

type CreateStorageConfigKpfsInfo struct {
	FileSystemId   *string `json:"FileSystemId,omitempty" name:"FileSystemId"`
	SystemFilePath *string `json:"SystemFilePath,omitempty" name:"SystemFilePath"`
	MntProtocol    *string `json:"MntProtocol,omitempty" name:"MntProtocol"`
}
type CreateStorageConfigKs3Info struct {
	BucketName *string `json:"BucketName,omitempty" name:"BucketName"`
	BucketPath *string `json:"BucketPath,omitempty" name:"BucketPath"`
}
type CreateStorageConfigUsers struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type CreateStorageConfigSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyStorageConfigKs3Info struct {
	BucketName *string `json:"BucketName,omitempty" name:"BucketName"`
	BucketPath *string `json:"BucketPath,omitempty" name:"BucketPath"`
}
type ModifyStorageConfigUsers struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyStorageConfigSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type DescribeStorageConfigsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type ModifyNotebookStorageConfigs struct {
	StorageConfigId   *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	MountPath         *string `json:"MountPath,omitempty" name:"MountPath"`
	StorageConfigType *string `json:"StorageConfigType,omitempty" name:"StorageConfigType"`
	MountProtocol     *string `json:"MountProtocol,omitempty" name:"MountProtocol"`
}
type ModifyNotebookServiceConfigs struct {
	Service             *string `json:"Service,omitempty" name:"Service"`
	Port                *int    `json:"Port,omitempty" name:"Port"`
	EnablePublicNetwork *bool   `json:"EnablePublicNetwork,omitempty" name:"EnablePublicNetwork"`
}
type ModifyNotebookAutoSaveConfig struct {
	ImageType        *string `json:"ImageType,omitempty" name:"ImageType"`
	OfficialInstance *string `json:"OfficialInstance,omitempty" name:"OfficialInstance"`
	UserName         *string `json:"UserName,omitempty" name:"UserName"`
	Password         *string `json:"Password,omitempty" name:"Password"`
}
type ModifyNotebookEnvs struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type DescribeNotebooksFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateNotebookStorageConfigs struct {
	StorageConfigId   *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	MountPath         *string `json:"MountPath,omitempty" name:"MountPath"`
	StorageConfigType *string `json:"StorageConfigType,omitempty" name:"StorageConfigType"`
	MountProtocol     *string `json:"MountProtocol,omitempty" name:"MountProtocol"`
}
type CreateNotebookServiceConfigs struct {
	Service             *string `json:"Service,omitempty" name:"Service"`
	Port                *int    `json:"Port,omitempty" name:"Port"`
	EnablePublicNetwork *bool   `json:"EnablePublicNetwork,omitempty" name:"EnablePublicNetwork"`
}
type CreateNotebookAutoSaveConfig struct {
	ImageType        *string `json:"ImageType,omitempty" name:"ImageType"`
	OfficialInstance *string `json:"OfficialInstance,omitempty" name:"OfficialInstance"`
	UserName         *string `json:"UserName,omitempty" name:"UserName"`
	Password         *string `json:"Password,omitempty" name:"Password"`
}
type CreateNotebookVolumeConfig struct {
	VolumeSize *int    `json:"VolumeSize,omitempty" name:"VolumeSize"`
	VolumeType *string `json:"VolumeType,omitempty" name:"VolumeType"`
}
type CreateNotebookEnvs struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type CreateImageAccessList struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type CreateImageSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyImageAccessList struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyImageSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type DescribeImagesFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateInferenceCmdOptions struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type CreateInferenceEnv struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type CreateInferenceAutoScaleStrategyMetricStrategy struct {
	CpuUtilization *int `json:"CpuUtilization,omitempty" name:"CpuUtilization"`
	MemUtilization *int `json:"MemUtilization,omitempty" name:"MemUtilization"`
	MinReplicas    *int `json:"MinReplicas,omitempty" name:"MinReplicas"`
	MaxReplicas    *int `json:"MaxReplicas,omitempty" name:"MaxReplicas"`
}
type CreateInferenceAutoScaleStrategy struct {
	Mode           *string                                         `json:"Mode,omitempty" name:"Mode"`
	MetricStrategy *CreateInferenceAutoScaleStrategyMetricStrategy `json:"MetricStrategy,omitempty" name:"MetricStrategy"`
}
type CreateInferenceStorageConfigs struct {
	StorageConfigId   *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	StorageConfigType *string `json:"StorageConfigType,omitempty" name:"StorageConfigType"`
	MountPath         *string `json:"MountPath,omitempty" name:"MountPath"`
	MountProtocol     *string `json:"MountProtocol,omitempty" name:"MountProtocol"`
}
type ModifyTerminatePolicyUseRatePolicy struct {
	Cpu    *string `json:"Cpu,omitempty" name:"Cpu"`
	Memory *string `json:"Memory,omitempty" name:"Memory"`
	Gpu    *string `json:"Gpu,omitempty" name:"Gpu"`
	Hour   *int    `json:"Hour,omitempty" name:"Hour"`
}
type DescribeTerminatePolicyFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateTerminatePolicyUseRatePolicy struct {
	Cpu    *string `json:"Cpu,omitempty" name:"Cpu"`
	Memory *string `json:"Memory,omitempty" name:"Memory"`
	Gpu    *string `json:"Gpu,omitempty" name:"Gpu"`
	Hour   *int    `json:"Hour,omitempty" name:"Hour"`
}
type ModifyApikeyCostQuotas struct {
	QuotaType      *string `json:"QuotaType,omitempty" name:"QuotaType"`
	QuotaLimit     *string `json:"QuotaLimit,omitempty" name:"QuotaLimit"`
	PeriodValue    *string `json:"PeriodValue,omitempty" name:"PeriodValue"`
	Status         *int    `json:"Status,omitempty" name:"Status"`
	AlertEnabled   *bool   `json:"AlertEnabled,omitempty" name:"AlertEnabled"`
	AlertThreshold *int    `json:"AlertThreshold,omitempty" name:"AlertThreshold"`
}
type CreateApikeyCostQuotas struct {
	QuotaType      *string `json:"QuotaType,omitempty" name:"QuotaType"`
	QuotaLimit     *string `json:"QuotaLimit,omitempty" name:"QuotaLimit"`
	PeriodValue    *string `json:"PeriodValue,omitempty" name:"PeriodValue"`
	Status         *int    `json:"Status,omitempty" name:"Status"`
	AlertEnabled   *bool   `json:"AlertEnabled,omitempty" name:"AlertEnabled"`
	AlertThreshold *int    `json:"AlertThreshold,omitempty" name:"AlertThreshold"`
}
type DescribeTrainJobPodsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type DescribeInferencesFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type SetInferenceAutoScaleStrategyAutoScaleStrategyMetricStrategy struct {
	CpuUtilization *int `json:"CpuUtilization,omitempty" name:"CpuUtilization"`
	MemUtilization *int `json:"MemUtilization,omitempty" name:"MemUtilization"`
	MinReplicas    *int `json:"MinReplicas,omitempty" name:"MinReplicas"`
	MaxReplicas    *int `json:"MaxReplicas,omitempty" name:"MaxReplicas"`
}
type SetInferenceAutoScaleStrategyAutoScaleStrategy struct {
	Mode           *string                                                       `json:"Mode,omitempty" name:"Mode"`
	MetricStrategy *SetInferenceAutoScaleStrategyAutoScaleStrategyMetricStrategy `json:"MetricStrategy,omitempty" name:"MetricStrategy"`
}
type ModifyInferenceEnv struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type ModifyInferenceCmdOptions struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}
type DescribeResourcePoolsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type DescribeResourcePoolInstancesFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateInferenceEndpointRateLimit struct {
	RPM *int `json:"RPM,omitempty" name:"RPM"`
	TPM *int `json:"TPM,omitempty" name:"TPM"`
}
type CreateInferenceEndpointQuotaLimit struct {
	QuotaLimitCycle  *string `json:"QuotaLimitCycle,omitempty" name:"QuotaLimitCycle"`
	CustomCycle      *int    `json:"CustomCycle,omitempty" name:"CustomCycle"`
	QuotaLimitAmount *int64  `json:"QuotaLimitAmount,omitempty" name:"QuotaLimitAmount"`
}
type DescribeInferenceEndpointsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type EnableEndpointRateLimitRateLimit struct {
	TPM *int `json:"TPM,omitempty" name:"TPM"`
	RPM *int `json:"RPM,omitempty" name:"RPM"`
}
type DescribeQueuesFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateQueueCapabilityGPUInfos struct {
	GPUType *string `json:"GPUType,omitempty" name:"GPUType"`
	GPUNum  *int    `json:"GPUNum,omitempty" name:"GPUNum"`
}
type CreateQueueCapability struct {
	CPUNum    *int                             `json:"CPUNum,omitempty" name:"CPUNum"`
	MemoryNum *int                             `json:"MemoryNum,omitempty" name:"MemoryNum"`
	GPUInfos  []*CreateQueueCapabilityGPUInfos `json:"GPUInfos,omitempty" name:"GPUInfos"`
	VolumeNum *int                             `json:"VolumeNum,omitempty" name:"VolumeNum"`
}
type CreateQueueNodeSpec struct {
	GPUType      *string   `json:"GPUType,omitempty" name:"GPUType"`
	HostType     *string   `json:"HostType,omitempty" name:"HostType"`
	NodeNum      *int      `json:"NodeNum,omitempty" name:"NodeNum"`
	SpecifyNodes []*string `json:"SpecifyNodes,omitempty" name:"SpecifyNodes"`
}
type CreateQueueAccessList struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type CreateQueueSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type CreateQueueResourceReservation struct {
	Enabled                     *bool `json:"Enabled,omitempty" name:"Enabled"`
	LargeTaskGPUThreshold       *int  `json:"LargeTaskGPUThreshold,omitempty" name:"LargeTaskGPUThreshold"`
	AutoEnableAfterQueueMinutes *int  `json:"AutoEnableAfterQueueMinutes,omitempty" name:"AutoEnableAfterQueueMinutes"`
	ReserveTimeoutMinutes       *int  `json:"ReserveTimeoutMinutes,omitempty" name:"ReserveTimeoutMinutes"`
}
type ModifyQueueCapabilityGPUInfos struct {
	GPUType *string `json:"GPUType,omitempty" name:"GPUType"`
	GPUNum  *int    `json:"GPUNum,omitempty" name:"GPUNum"`
}
type ModifyQueueCapability struct {
	CPUNum    *int                             `json:"CPUNum,omitempty" name:"CPUNum"`
	MemoryNum *int                             `json:"MemoryNum,omitempty" name:"MemoryNum"`
	GPUInfos  []*ModifyQueueCapabilityGPUInfos `json:"GPUInfos,omitempty" name:"GPUInfos"`
	VolumeNum *int                             `json:"VolumeNum,omitempty" name:"VolumeNum"`
}
type ModifyQueueAccessList struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyQueueSharedGroupList struct {
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyQueueNodeSpec struct {
	GPUType      *string   `json:"GPUType,omitempty" name:"GPUType"`
	HostType     *string   `json:"HostType,omitempty" name:"HostType"`
	NodeNum      *int      `json:"NodeNum,omitempty" name:"NodeNum"`
	SpecifyNodes []*string `json:"SpecifyNodes,omitempty" name:"SpecifyNodes"`
}
type ModifyQueueResourceReservation struct {
	Enabled                     *bool `json:"Enabled,omitempty" name:"Enabled"`
	LargeTaskGPUThreshold       *int  `json:"LargeTaskGPUThreshold,omitempty" name:"LargeTaskGPUThreshold"`
	AutoEnableAfterQueueMinutes *int  `json:"AutoEnableAfterQueueMinutes,omitempty" name:"AutoEnableAfterQueueMinutes"`
	ReserveTimeoutMinutes       *int  `json:"ReserveTimeoutMinutes,omitempty" name:"ReserveTimeoutMinutes"`
}
type CreateAgentProductCodeConfig struct {
	Path                      *string   `json:"Path,omitempty" name:"Path"`
	AccessKey                 *string   `json:"AccessKey,omitempty" name:"AccessKey"`
	SecretKey                 *string   `json:"SecretKey,omitempty" name:"SecretKey"`
	Bucket                    *string   `json:"Bucket,omitempty" name:"Bucket"`
	Language                  *string   `json:"Language,omitempty" name:"Language"`
	Command                   []*string `json:"Command,omitempty" name:"Command"`
	Checksum                  *string   `json:"Checksum,omitempty" name:"Checksum"`
	AgentKernelContractDigest *string   `json:"AgentKernelContractDigest,omitempty" name:"AgentKernelContractDigest"`
}
type CreateAgentProductContainerConfig struct {
	ImageType            *string   `json:"ImageType,omitempty" name:"ImageType"`
	EnterpriseInstance   *string   `json:"EnterpriseInstance,omitempty" name:"EnterpriseInstance"`
	EnterpriseInstanceId *string   `json:"EnterpriseInstanceId,omitempty" name:"EnterpriseInstanceId"`
	NameSpace            *string   `json:"NameSpace,omitempty" name:"NameSpace"`
	ImageRepo            *string   `json:"ImageRepo,omitempty" name:"ImageRepo"`
	ImageVersion         *string   `json:"ImageVersion,omitempty" name:"ImageVersion"`
	ImageAddr            *string   `json:"ImageAddr,omitempty" name:"ImageAddr"`
	UserName             *string   `json:"UserName,omitempty" name:"UserName"`
	Password             *string   `json:"Password,omitempty" name:"Password"`
	Visibility           *string   `json:"Visibility,omitempty" name:"Visibility"`
	RequireCredential    *bool     `json:"RequireCredential,omitempty" name:"RequireCredential"`
	Command              []*string `json:"Command,omitempty" name:"Command"`
	Port                 *int      `json:"Port,omitempty" name:"Port"`
}
type CreateAgentProductResource struct {
	Cpu    *int `json:"Cpu,omitempty" name:"Cpu"`
	Memory *int `json:"Memory,omitempty" name:"Memory"`
}
type CreateAgentProductScaling struct {
	MinReplicas    *int `json:"MinReplicas,omitempty" name:"MinReplicas"`
	MaxReplicas    *int `json:"MaxReplicas,omitempty" name:"MaxReplicas"`
	QpsPerInstance *int `json:"QpsPerInstance,omitempty" name:"QpsPerInstance"`
}
type CreateAgentProductStorage struct {
	MountPath *string `json:"MountPath,omitempty" name:"MountPath"`
	SizeGi    *int    `json:"SizeGi,omitempty" name:"SizeGi"`
}
type CreateAgentProductKS3MountConfig struct {
	BucketName *string `json:"BucketName,omitempty" name:"BucketName"`
	BucketPath *string `json:"BucketPath,omitempty" name:"BucketPath"`
	Endpoint   *string `json:"Endpoint,omitempty" name:"Endpoint"`
	MountDir   *string `json:"MountDir,omitempty" name:"MountDir"`
	ReadOnly   *bool   `json:"ReadOnly,omitempty" name:"ReadOnly"`
	AkId       *string `json:"AkId,omitempty" name:"AkId"`
	AkSecret   *string `json:"AkSecret,omitempty" name:"AkSecret"`
}
type CreateAgentProductSessionAffinity struct {
	Enabled *bool   `json:"Enabled,omitempty" name:"Enabled"`
	Type    *string `json:"Type,omitempty" name:"Type"`
	MaxAge  *int    `json:"MaxAge,omitempty" name:"MaxAge"`
}
type CreateAgentProductNetwork struct {
	EnablePublicAccess   *bool   `json:"EnablePublicAccess,omitempty" name:"EnablePublicAccess"`
	EnableVpcAccess      *bool   `json:"EnableVpcAccess,omitempty" name:"EnableVpcAccess"`
	VpcId                *string `json:"VpcId,omitempty" name:"VpcId"`
	VpcName              *string `json:"VpcName,omitempty" name:"VpcName"`
	SubnetId             *string `json:"SubnetId,omitempty" name:"SubnetId"`
	SubnetName           *string `json:"SubnetName,omitempty" name:"SubnetName"`
	SecurityGroupId      *string `json:"SecurityGroupId,omitempty" name:"SecurityGroupId"`
	SecurityGroupName    *string `json:"SecurityGroupName,omitempty" name:"SecurityGroupName"`
	AvailabilityZone     *string `json:"AvailabilityZone,omitempty" name:"AvailabilityZone"`
	AvailabilityZoneName *string `json:"AvailabilityZoneName,omitempty" name:"AvailabilityZoneName"`
}
type CreateAgentProductAccess struct {
	AuthType  *string `json:"AuthType,omitempty" name:"AuthType"`
	IamRole   *string `json:"IamRole,omitempty" name:"IamRole"`
	IsPrivate *bool   `json:"IsPrivate,omitempty" name:"IsPrivate"`
}
type CreateAgentProductAdvancedEnvironmentVariables struct {
	Key         *string `json:"Key,omitempty" name:"Key"`
	Value       *string `json:"Value,omitempty" name:"Value"`
	IsSensitive *bool   `json:"IsSensitive,omitempty" name:"IsSensitive"`
}
type CreateAgentProductAdvancedComponentConfigKnowledgeBase struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductAdvancedComponentConfigMemory struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductAdvancedComponentConfigSandbox struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductAdvancedComponentConfigSkillWorkspace struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductAdvancedComponentConfigSessionManagement struct {
	SessionResourceId *string `json:"SessionResourceId,omitempty" name:"SessionResourceId"`
	Password          *string `json:"Password,omitempty" name:"Password"`
}
type CreateAgentProductAdvancedComponentConfigA2ASpace struct {
	RuntimeProfile *string `json:"RuntimeProfile,omitempty" name:"RuntimeProfile"`
}
type CreateAgentProductAdvancedComponentConfig struct {
	KnowledgeBase     *CreateAgentProductAdvancedComponentConfigKnowledgeBase     `json:"KnowledgeBase,omitempty" name:"KnowledgeBase"`
	Memory            *CreateAgentProductAdvancedComponentConfigMemory            `json:"Memory,omitempty" name:"Memory"`
	Sandbox           *CreateAgentProductAdvancedComponentConfigSandbox           `json:"Sandbox,omitempty" name:"Sandbox"`
	SkillWorkspace    *CreateAgentProductAdvancedComponentConfigSkillWorkspace    `json:"SkillWorkspace,omitempty" name:"SkillWorkspace"`
	SessionManagement *CreateAgentProductAdvancedComponentConfigSessionManagement `json:"SessionManagement,omitempty" name:"SessionManagement"`
	A2ASpace          *CreateAgentProductAdvancedComponentConfigA2ASpace          `json:"A2ASpace,omitempty" name:"A2ASpace"`
}
type CreateAgentProductAdvanced struct {
	EnableObservability  *bool                                             `json:"EnableObservability,omitempty" name:"EnableObservability"`
	EnvironmentVariables []*CreateAgentProductAdvancedEnvironmentVariables `json:"EnvironmentVariables,omitempty" name:"EnvironmentVariables"`
	Tags                 []*string                                         `json:"Tags,omitempty" name:"Tags"`
	InboundIdentityAuth  *string                                           `json:"InboundIdentityAuth,omitempty" name:"InboundIdentityAuth"`
	ProjectName          *string                                           `json:"ProjectName,omitempty" name:"ProjectName"`
	ProjectId            *int                                              `json:"ProjectId,omitempty" name:"ProjectId"`
	DeployMode           *string                                           `json:"DeployMode,omitempty" name:"DeployMode"`
	ComponentConfig      *CreateAgentProductAdvancedComponentConfig        `json:"ComponentConfig,omitempty" name:"ComponentConfig"`
	IsPrivate            *bool                                             `json:"IsPrivate,omitempty" name:"IsPrivate"`
}
type CreateAgentProductComponentConfigKnowledgeBase struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductComponentConfigMemory struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductComponentConfigSandbox struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductComponentConfigSkillWorkspace struct {
	Id     *string `json:"Id,omitempty" name:"Id"`
	Name   *string `json:"Name,omitempty" name:"Name"`
	ApiKey *string `json:"ApiKey,omitempty" name:"ApiKey"`
}
type CreateAgentProductComponentConfigSessionManagement struct {
	SessionResourceId *string `json:"SessionResourceId,omitempty" name:"SessionResourceId"`
	Password          *string `json:"Password,omitempty" name:"Password"`
}
type CreateAgentProductComponentConfigA2ASpace struct {
	RuntimeProfile *string `json:"RuntimeProfile,omitempty" name:"RuntimeProfile"`
}
type CreateAgentProductComponentConfig struct {
	KnowledgeBase     *CreateAgentProductComponentConfigKnowledgeBase     `json:"KnowledgeBase,omitempty" name:"KnowledgeBase"`
	Memory            *CreateAgentProductComponentConfigMemory            `json:"Memory,omitempty" name:"Memory"`
	Sandbox           *CreateAgentProductComponentConfigSandbox           `json:"Sandbox,omitempty" name:"Sandbox"`
	SkillWorkspace    *CreateAgentProductComponentConfigSkillWorkspace    `json:"SkillWorkspace,omitempty" name:"SkillWorkspace"`
	SessionManagement *CreateAgentProductComponentConfigSessionManagement `json:"SessionManagement,omitempty" name:"SessionManagement"`
	A2ASpace          *CreateAgentProductComponentConfigA2ASpace          `json:"A2ASpace,omitempty" name:"A2ASpace"`
}
type CreateAgentProductUiConfig struct {
	Profile *string `json:"Profile,omitempty" name:"Profile"`
	Path    *string `json:"Path,omitempty" name:"Path"`
	Url     *string `json:"Url,omitempty" name:"Url"`
}
type CreateAgentProductMemoryConfig struct {
	MemorySystem      *string `json:"MemorySystem,omitempty" name:"MemorySystem"`
	Mem0InstanceId    *string `json:"Mem0InstanceId,omitempty" name:"Mem0InstanceId"`
	Mem0InstanceName  *string `json:"Mem0InstanceName,omitempty" name:"Mem0InstanceName"`
	Mem0Region        *string `json:"Mem0Region,omitempty" name:"Mem0Region"`
	LanceDbDeployMode *string `json:"LanceDbDeployMode,omitempty" name:"LanceDbDeployMode"`
	LanceDbKs3Uri     *string `json:"LanceDbKs3Uri,omitempty" name:"LanceDbKs3Uri"`
}
type DescribeInferencePodsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type CreateSessionTags struct {
	Key *string `json:"key,omitempty" name:"key"`
}
type ListSessionsTagFilters struct {
	Key *string `json:"key,omitempty" name:"key"`
}
type AddSkillsToSkillSpaceSkills struct {
	SkillId        *string `json:"SkillId,omitempty" name:"SkillId"`
	SkillVersionId *string `json:"SkillVersionId,omitempty" name:"SkillVersionId"`
}
type CreateAccessGroupUsers struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type ModifyAccessGroupUsers struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type DescribeAccessGroupsFilter struct {
	Name  *string   `json:"Name,omitempty" name:"Name"`
	Value []*string `json:"Value,omitempty" name:"Value"`
}
type AddAccessGroupMembersUsers struct {
	UserId     *string `json:"UserId,omitempty" name:"UserId"`
	Permission *string `json:"Permission,omitempty" name:"Permission"`
}
type CreateUsageDownloadTaskFilter struct {
	ModelName  []*string `json:"ModelName,omitempty" name:"ModelName"`
	EndPointID []*string `json:"EndPointID,omitempty" name:"EndPointID"`
	KeyId      []*string `json:"KeyId,omitempty" name:"KeyId"`
	ProjectId  []*string `json:"ProjectId,omitempty" name:"ProjectId"`
}
type BatchModifyQueueUserQuotaQuotaItemsAbsoluteLimit struct {
	CPUNum    *int `json:"CPUNum,omitempty" name:"CPUNum"`
	GPUNum    *int `json:"GPUNum,omitempty" name:"GPUNum"`
	MemoryNum *int `json:"MemoryNum,omitempty" name:"MemoryNum"`
	VolumeNum *int `json:"VolumeNum,omitempty" name:"VolumeNum"`
}
type BatchModifyQueueUserQuotaQuotaItems struct {
	SubAccountId  *string                                           `json:"SubAccountId,omitempty" name:"SubAccountId"`
	LimitMode     *string                                           `json:"LimitMode,omitempty" name:"LimitMode"`
	PercentLimit  *int                                              `json:"PercentLimit,omitempty" name:"PercentLimit"`
	AbsoluteLimit *BatchModifyQueueUserQuotaQuotaItemsAbsoluteLimit `json:"AbsoluteLimit,omitempty" name:"AbsoluteLimit"`
}

type CreateResourcePoolRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolName      *string   `json:"ResourcePoolName,omitempty" name:"ResourcePoolName"`
	Description           *string   `json:"Description,omitempty" name:"Description"`
	VpcId                 *string   `json:"VpcId,omitempty" name:"VpcId"`
	ResourcePoolType      *string   `json:"ResourcePoolType,omitempty" name:"ResourcePoolType"`
	ClusterId             *string   `json:"ClusterId,omitempty" name:"ClusterId"`
	EnableKPFSPerformance *bool     `json:"EnableKPFSPerformance,omitempty" name:"EnableKPFSPerformance"`
	FileSystemId          *string   `json:"FileSystemId,omitempty" name:"FileSystemId"`
	EnableKlog            *string   `json:"EnableKlog,omitempty" name:"EnableKlog"`
	LogProjectName        *string   `json:"LogProjectName,omitempty" name:"LogProjectName"`
	Overallocate          *bool     `json:"Overallocate,omitempty" name:"Overallocate"`
	Components            []*string `json:"Components,omitempty" name:"Components"`
	EnableVolume          *bool     `json:"EnableVolume,omitempty" name:"EnableVolume"`
	VolumeChargeType      *string   `json:"VolumeChargeType,omitempty" name:"VolumeChargeType"`
	ProjectId             *string   `json:"ProjectId,omitempty" name:"ProjectId"`
	VolumeQuota           *int      `json:"VolumeQuota,omitempty" name:"VolumeQuota"`
	KceVersion            *string   `json:"KceVersion,omitempty" name:"KceVersion"`
}

func (r *CreateResourcePoolRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateResourcePoolResponse struct {
	*ksyunhttp.BaseResponse
	ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
	RequestId      *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateResourcePoolResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateResourcePoolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateStorageConfigRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigName *string                               `json:"StorageConfigName,omitempty" name:"StorageConfigName"`
	Description       *string                               `json:"Description,omitempty" name:"Description"`
	Type              *string                               `json:"Type,omitempty" name:"Type"`
	MountPath         *string                               `json:"MountPath,omitempty" name:"MountPath"`
	KpfsInfo          *CreateStorageConfigKpfsInfo          `json:"KpfsInfo,omitempty" name:"KpfsInfo"`
	Ks3Info           *CreateStorageConfigKs3Info           `json:"Ks3Info,omitempty" name:"Ks3Info"`
	Users             []*CreateStorageConfigUsers           `json:"Users,omitempty" name:"Users"`
	DatasetPermission *string                               `json:"DatasetPermission,omitempty" name:"DatasetPermission"`
	SharedGroupList   []*CreateStorageConfigSharedGroupList `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
	Prefetch          *bool                                 `json:"Prefetch,omitempty" name:"Prefetch"`
	Ak                *string                               `json:"Ak,omitempty" name:"Ak"`
	Sk                *string                               `json:"Sk,omitempty" name:"Sk"`
}

func (r *CreateStorageConfigRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateStorageConfigResponse struct {
	*ksyunhttp.BaseResponse
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
	RequestId       *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateStorageConfigResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateStorageConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyStorageConfigRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId   *string                               `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	StorageConfigName *string                               `json:"StorageConfigName,omitempty" name:"StorageConfigName"`
	Description       *string                               `json:"Description,omitempty" name:"Description"`
	MountPath         *string                               `json:"MountPath,omitempty" name:"MountPath"`
	Ks3Info           *ModifyStorageConfigKs3Info           `json:"Ks3Info,omitempty" name:"Ks3Info"`
	Users             []*ModifyStorageConfigUsers           `json:"Users,omitempty" name:"Users"`
	DatasetPermission *string                               `json:"DatasetPermission,omitempty" name:"DatasetPermission"`
	SharedGroupList   []*ModifyStorageConfigSharedGroupList `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
	Prefetch          *bool                                 `json:"Prefetch,omitempty" name:"Prefetch"`
	Ak                *string                               `json:"Ak,omitempty" name:"Ak"`
	Sk                *string                               `json:"Sk,omitempty" name:"Sk"`
}

func (r *ModifyStorageConfigRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyStorageConfigResponse struct {
	*ksyunhttp.BaseResponse
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
	RequestId       *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyStorageConfigResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyStorageConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeStorageConfigsRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId []*string                       `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	Filter          []*DescribeStorageConfigsFilter `json:"Filter,omitempty" name:"Filter"`
	PageSize        *int                            `json:"PageSize,omitempty" name:"PageSize"`
	Page            *int                            `json:"Page,omitempty" name:"Page"`
}

func (r *DescribeStorageConfigsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeStorageConfigsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId        *string `json:"RequestId" name:"RequestId"`
	PageSize         *int    `json:"PageSize" name:"PageSize"`
	Page             *int    `json:"Page" name:"Page"`
	TotalCount       *int    `json:"TotalCount" name:"TotalCount"`
	StorageConfigSet []struct {
		StorageConfigId   *string `json:"StorageConfigId" name:"StorageConfigId"`
		StorageConfigName *string `json:"StorageConfigName" name:"StorageConfigName"`
		Description       *string `json:"Description" name:"Description"`
		Type              *string `json:"Type" name:"Type"`
		MountPath         *string `json:"MountPath" name:"MountPath"`
		Ak                *string `json:"Ak" name:"Ak"`
		KpfsInfo          struct {
			FileSystemId   *string `json:"FileSystemId" name:"FileSystemId"`
			FileSystemName *string `json:"FileSystemName" name:"FileSystemName"`
			SystemFilePath *string `json:"SystemFilePath" name:"SystemFilePath"`
			MntProtocol    *string `json:"MntProtocol" name:"MntProtocol"`
			ClusterName    *string `json:"ClusterName" name:"ClusterName"`
		} `json:"KpfsInfo" name:"KpfsInfo"`
		Ks3Info struct {
			BucketName *string `json:"BucketName" name:"BucketName"`
			BucketPath *string `json:"BucketPath" name:"BucketPath"`
			Endpoint   *string `json:"Endpoint" name:"Endpoint"`
		} `json:"Ks3Info" name:"Ks3Info"`
		CreatorId  *string `json:"CreatorId" name:"CreatorId"`
		CreateTime *string `json:"CreateTime" name:"CreateTime"`
		Users      []struct {
			UserId     *string `json:"UserId" name:"UserId"`
			Permission *string `json:"Permission" name:"Permission"`
		} `json:"Users" name:"Users"`
		DatasetPermission *string `json:"DatasetPermission" name:"DatasetPermission"`
		SharedGroupList   []struct {
			AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
			Permission    *string `json:"Permission" name:"Permission"`
		} `json:"SharedGroupList" name:"SharedGroupList"`
		Prefetch *bool `json:"Prefetch" name:"Prefetch"`
	} `json:"StorageConfigSet"`
}

func (r *DescribeStorageConfigsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeStorageConfigsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteStorageConfigRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
}

func (r *DeleteStorageConfigRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteStorageConfigResponse struct {
	*ksyunhttp.BaseResponse
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
	RequestId       *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteStorageConfigResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteStorageConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SaveNotebookImageRequest struct {
	*ksyunhttp.BaseRequest
	ImageName           *string `json:"ImageName,omitempty" name:"ImageName"`
	Description         *string `json:"Description,omitempty" name:"Description"`
	ImageType           *string `json:"ImageType,omitempty" name:"ImageType"`
	Namespace           *string `json:"Namespace,omitempty" name:"Namespace"`
	NamespacePermission *string `json:"NamespacePermission,omitempty" name:"NamespacePermission"`
	ImageRepo           *string `json:"ImageRepo,omitempty" name:"ImageRepo"`
	ImageVersion        *string `json:"ImageVersion,omitempty" name:"ImageVersion"`
	OfficialInstance    *string `json:"OfficialInstance,omitempty" name:"OfficialInstance"`
	UserName            *string `json:"UserName,omitempty" name:"UserName"`
	Password            *string `json:"Password,omitempty" name:"Password"`
	ImagePermission     *string `json:"ImagePermission,omitempty" name:"ImagePermission"`
	NotebookId          *string `json:"NotebookId,omitempty" name:"NotebookId"`
	ImageDomain         *string `json:"ImageDomain,omitempty" name:"ImageDomain"`
}

func (r *SaveNotebookImageRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type SaveNotebookImageResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *SaveNotebookImageResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SaveNotebookImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyNotebookRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId             *string                         `json:"NotebookId,omitempty" name:"NotebookId"`
	NotebookName           *string                         `json:"NotebookName,omitempty" name:"NotebookName"`
	Description            *string                         `json:"Description,omitempty" name:"Description"`
	ImageId                *string                         `json:"ImageId,omitempty" name:"ImageId"`
	QueueName              *string                         `json:"QueueName,omitempty" name:"QueueName"`
	GPUType                *string                         `json:"GPUType,omitempty" name:"GPUType"`
	GPUNumber              *string                         `json:"GPUNumber,omitempty" name:"GPUNumber"`
	CPUNum                 *int                            `json:"CPUNum,omitempty" name:"CPUNum"`
	Memory                 *int                            `json:"Memory,omitempty" name:"Memory"`
	AccessType             *string                         `json:"AccessType,omitempty" name:"AccessType"`
	EnablePublicNetworkSsh *bool                           `json:"EnablePublicNetworkSsh,omitempty" name:"EnablePublicNetworkSsh"`
	SshAuthorizedKeys      *string                         `json:"SshAuthorizedKeys,omitempty" name:"SshAuthorizedKeys"`
	StorageConfigs         []*ModifyNotebookStorageConfigs `json:"StorageConfigs,omitempty" name:"StorageConfigs"`
	ServiceConfigs         []*ModifyNotebookServiceConfigs `json:"ServiceConfigs,omitempty" name:"ServiceConfigs"`
	AutoSave               *bool                           `json:"AutoSave,omitempty" name:"AutoSave"`
	RunOnCPU               *string                         `json:"RunOnCPU,omitempty" name:"RunOnCPU"`
	EnableSSH              *string                         `json:"EnableSSH,omitempty" name:"EnableSSH"`
	SSHPort                *int                            `json:"SSHPort,omitempty" name:"SSHPort"`
	SSHAuthorizedKeys      *string                         `json:"SSHAuthorizedKeys,omitempty" name:"SSHAuthorizedKeys"`
	EnablePublicNetworkSSH *bool                           `json:"EnablePublicNetworkSSH,omitempty" name:"EnablePublicNetworkSSH"`
	AllocationId           *string                         `json:"AllocationId,omitempty" name:"AllocationId"`
	ImageTagId             *string                         `json:"ImageTagId,omitempty" name:"ImageTagId"`
	ImageSource            *string                         `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageRepoId            *string                         `json:"ImageRepoId,omitempty" name:"ImageRepoId"`
	ImageRegistryId        *string                         `json:"ImageRegistryId,omitempty" name:"ImageRegistryId"`
	AutoSaveConfig         *ModifyNotebookAutoSaveConfig   `json:"AutoSaveConfig,omitempty" name:"AutoSaveConfig"`
	Envs                   []*ModifyNotebookEnvs           `json:"Envs,omitempty" name:"Envs"`
}

func (r *ModifyNotebookRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyNotebookResponse struct {
	*ksyunhttp.BaseResponse
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
	RequestId  *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyNotebookResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteNotebookRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId          *string `json:"NotebookId,omitempty" name:"NotebookId"`
	VolumeReclaimPolicy *string `json:"VolumeReclaimPolicy,omitempty" name:"VolumeReclaimPolicy"`
}

func (r *DeleteNotebookRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteNotebookResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
}

func (r *DeleteNotebookResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNotebooksRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId   []*string                  `json:"NotebookId,omitempty" name:"NotebookId"`
	Name         *string                    `json:"Name,omitempty" name:"Name"`
	Page         *int                       `json:"Page,omitempty" name:"Page"`
	PageSize     *int                       `json:"PageSize,omitempty" name:"PageSize"`
	Filter       []*DescribeNotebooksFilter `json:"Filter,omitempty" name:"Filter"`
	QueueId      *string                    `json:"QueueId,omitempty" name:"QueueId"`
	EnableVolume *bool                      `json:"EnableVolume,omitempty" name:"EnableVolume"`
	Scope        *string                    `json:"Scope,omitempty" name:"Scope"`
}

func (r *DescribeNotebooksRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeNotebooksResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Notebooks []struct {
		NotebookId   *string `json:"NotebookId" name:"NotebookId"`
		NotebookName *string `json:"NotebookName" name:"NotebookName"`
		Description  *string `json:"Description" name:"Description"`
		Status       struct {
			State         *string `json:"State" name:"State"`
			SubmitTime    *string `json:"SubmitTime" name:"SubmitTime"`
			StartTime     *string `json:"StartTime" name:"StartTime"`
			EndTime       *string `json:"EndTime" name:"EndTime"`
			Message       *string `json:"Message" name:"Message"`
			ExecutionTime *string `json:"ExecutionTime" name:"ExecutionTime"`
		} `json:"Status" name:"Status"`
		AutoSave               *bool   `json:"AutoSave" name:"AutoSave"`
		ImageSaveStatus        *string `json:"ImageSaveStatus" name:"ImageSaveStatus"`
		ImageId                *string `json:"ImageId" name:"ImageId"`
		GPUType                *string `json:"GPUType" name:"GPUType"`
		GPUNumber              *string `json:"GPUNumber" name:"GPUNumber"`
		CreateUser             *string `json:"CreateUser" name:"CreateUser"`
		Namespace              *string `json:"Namespace" name:"Namespace"`
		ResourcePoolId         *string `json:"ResourcePoolId" name:"ResourcePoolId"`
		QueueName              *string `json:"QueueName" name:"QueueName"`
		AccessType             *string `json:"AccessType" name:"AccessType"`
		CreateTime             *string `json:"CreateTime" name:"CreateTime"`
		UpdateTime             *string `json:"UpdateTime" name:"UpdateTime"`
		AllocationId           *string `json:"AllocationId" name:"AllocationId"`
		EnableSSH              *bool   `json:"EnableSSH" name:"EnableSSH"`
		EnablePublicNetworkSSH *bool   `json:"EnablePublicNetworkSSH" name:"EnablePublicNetworkSSH"`
		SSHPort                *int    `json:"SSHPort" name:"SSHPort"`
		SSHAuthorizedKeys      *string `json:"SSHAuthorizedKeys" name:"SSHAuthorizedKeys"`
		PodIp                  *string `json:"PodIp" name:"PodIp"`
		ExternalIp             *string `json:"ExternalIp" name:"ExternalIp"`
		CPUNum                 *int    `json:"CPUNum" name:"CPUNum"`
		Memory                 *int    `json:"Memory" name:"Memory"`
		ImageUrl               *string `json:"ImageUrl" name:"ImageUrl"`
		ImageSource            *string `json:"ImageSource" name:"ImageSource"`
		ImageRegistryId        *string `json:"ImageRegistryId" name:"ImageRegistryId"`
		ImageRepoId            *string `json:"ImageRepoId" name:"ImageRepoId"`
		ImageTagId             *string `json:"ImageTagId" name:"ImageTagId"`
		ImageRegistryName      *string `json:"ImageRegistryName" name:"ImageRegistryName"`
		ImageRepoName          *string `json:"ImageRepoName" name:"ImageRepoName"`
		ImageTagName           *string `json:"ImageTagName" name:"ImageTagName"`
		StorageConfigs         []struct {
			StorageConfigId   *string `json:"StorageConfigId" name:"StorageConfigId"`
			MountPath         *string `json:"MountPath" name:"MountPath"`
			StorageConfigType *string `json:"StorageConfigType" name:"StorageConfigType"`
			MountProtocol     *string `json:"MountProtocol" name:"MountProtocol"`
		} `json:"StorageConfigs" name:"StorageConfigs"`
		ServiceConfigs []struct {
			Service             *string `json:"Service" name:"Service"`
			Port                *int    `json:"Port" name:"Port"`
			EnablePublicNetwork *bool   `json:"EnablePublicNetwork" name:"EnablePublicNetwork"`
		} `json:"ServiceConfigs" name:"ServiceConfigs"`
		Label struct {
			TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
		} `json:"Label" name:"Label"`
		EstimatedImageSize *float64 `json:"EstimatedImageSize" name:"EstimatedImageSize"`
		ComputeStatus      *string  `json:"ComputeStatus" name:"ComputeStatus"`
		RunOnCPU           *bool    `json:"RunOnCPU" name:"RunOnCPU"`
		NodeIp             *string  `json:"NodeIp" name:"NodeIp"`
		AutoSaveConfig     struct {
			ImageType        *string `json:"ImageType" name:"ImageType"`
			OfficialInstance *string `json:"OfficialInstance" name:"OfficialInstance"`
			UserName         *string `json:"UserName" name:"UserName"`
			Namespace        *string `json:"Namespace" name:"Namespace"`
			ImageRepo        *string `json:"ImageRepo" name:"ImageRepo"`
		} `json:"AutoSaveConfig" name:"AutoSaveConfig"`
		EnableVolume *bool `json:"EnableVolume" name:"EnableVolume"`
		VolumeConfig struct {
			VolumeType       *string `json:"VolumeType" name:"VolumeType"`
			VolumeSize       *int    `json:"VolumeSize" name:"VolumeSize"`
			VolumeId         *string `json:"VolumeId" name:"VolumeId"`
			AvailabilityZone *string `json:"AvailabilityZone" name:"AvailabilityZone"`
		} `json:"VolumeConfig" name:"VolumeConfig"`
		Envs []struct {
			Name  *string `json:"Name" name:"Name"`
			Value *string `json:"Value" name:"Value"`
		} `json:"Envs" name:"Envs"`
		Deleted    *bool   `json:"Deleted" name:"Deleted"`
		DeleteTime *string `json:"DeleteTime" name:"DeleteTime"`
		KceVersion *string `json:"KceVersion" name:"KceVersion"`
	} `json:"Notebooks"`
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Page       *int `json:"Page" name:"Page"`
	PageSize   *int `json:"PageSize" name:"PageSize"`
}

func (r *DescribeNotebooksResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNotebooksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateNotebookRequest struct {
	*ksyunhttp.BaseRequest
	NotebookName           *string                         `json:"NotebookName,omitempty" name:"NotebookName"`
	Description            *string                         `json:"Description,omitempty" name:"Description"`
	ResourcePoolId         *string                         `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	QueueName              *string                         `json:"QueueName,omitempty" name:"QueueName"`
	GPUType                *string                         `json:"GPUType,omitempty" name:"GPUType"`
	GPUNumber              *string                         `json:"GPUNumber,omitempty" name:"GPUNumber"`
	CPUNum                 *int                            `json:"CPUNum,omitempty" name:"CPUNum"`
	Memory                 *int                            `json:"Memory,omitempty" name:"Memory"`
	AccessType             *string                         `json:"AccessType,omitempty" name:"AccessType"`
	StorageConfigs         []*CreateNotebookStorageConfigs `json:"StorageConfigs,omitempty" name:"StorageConfigs"`
	AutoSave               *bool                           `json:"AutoSave,omitempty" name:"AutoSave"`
	ServiceConfigs         []*CreateNotebookServiceConfigs `json:"ServiceConfigs,omitempty" name:"ServiceConfigs"`
	ImageSource            *string                         `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageId                *string                         `json:"ImageId,omitempty" name:"ImageId"`
	ImageRegistryId        *string                         `json:"ImageRegistryId,omitempty" name:"ImageRegistryId"`
	ImageRepoId            *string                         `json:"ImageRepoId,omitempty" name:"ImageRepoId"`
	ImageTagId             *string                         `json:"ImageTagId,omitempty" name:"ImageTagId"`
	EnableSSH              *bool                           `json:"EnableSSH,omitempty" name:"EnableSSH"`
	SSHAuthorizedKeys      *string                         `json:"SSHAuthorizedKeys,omitempty" name:"SSHAuthorizedKeys"`
	SSHPort                *int                            `json:"SSHPort,omitempty" name:"SSHPort"`
	EnablePublicNetworkSSH *bool                           `json:"EnablePublicNetworkSSH,omitempty" name:"EnablePublicNetworkSSH"`
	AllocationId           *string                         `json:"AllocationId,omitempty" name:"AllocationId"`
	RunOnCPU               *string                         `json:"RunOnCPU,omitempty" name:"RunOnCPU"`
	AutoSaveConfig         *CreateNotebookAutoSaveConfig   `json:"AutoSaveConfig,omitempty" name:"AutoSaveConfig"`
	EnableVolume           *bool                           `json:"EnableVolume,omitempty" name:"EnableVolume"`
	VolumeConfig           *CreateNotebookVolumeConfig     `json:"VolumeConfig,omitempty" name:"VolumeConfig"`
	Envs                   []*CreateNotebookEnvs           `json:"Envs,omitempty" name:"Envs"`
}

func (r *CreateNotebookRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateNotebookResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
}

func (r *CreateNotebookResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableKlogRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	EnableKlog     *bool   `json:"EnableKlog,omitempty" name:"EnableKlog"`
	LogProjectName *string `json:"LogProjectName,omitempty" name:"LogProjectName"`
}

func (r *EnableKlogRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableKlogResponse struct {
	*ksyunhttp.BaseResponse
	RequestId      *string `json:"RequestId" name:"RequestId"`
	ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
}

func (r *EnableKlogResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableKlogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateImageRequest struct {
	*ksyunhttp.BaseRequest
	ImageName           *string                       `json:"ImageName,omitempty" name:"ImageName"`
	Description         *string                       `json:"Description,omitempty" name:"Description"`
	ImageType           *string                       `json:"ImageType,omitempty" name:"ImageType"`
	Namespace           *string                       `json:"Namespace,omitempty" name:"Namespace"`
	NamespacePermission *string                       `json:"NamespacePermission,omitempty" name:"NamespacePermission"`
	ImageRepo           *string                       `json:"ImageRepo,omitempty" name:"ImageRepo"`
	ImageVersion        *string                       `json:"ImageVersion,omitempty" name:"ImageVersion"`
	OfficialInstance    *string                       `json:"OfficialInstance,omitempty" name:"OfficialInstance"`
	UserName            *string                       `json:"UserName,omitempty" name:"UserName"`
	Password            *string                       `json:"Password,omitempty" name:"Password"`
	ImagePermission     *string                       `json:"ImagePermission,omitempty" name:"ImagePermission"`
	AccessList          []*CreateImageAccessList      `json:"AccessList,omitempty" name:"AccessList"`
	SharedGroupList     []*CreateImageSharedGroupList `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
}

func (r *CreateImageRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateImageResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *CreateImageResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteImageRequest struct {
	*ksyunhttp.BaseRequest
	ImageId *string `json:"ImageId,omitempty" name:"ImageId"`
}

func (r *DeleteImageRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteImageResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *DeleteImageResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyImageRequest struct {
	*ksyunhttp.BaseRequest
	ImageId         *string                       `json:"ImageId,omitempty" name:"ImageId"`
	ImageName       *string                       `json:"ImageName,omitempty" name:"ImageName"`
	ImagePermission *string                       `json:"ImagePermission,omitempty" name:"ImagePermission"`
	AccessList      []*ModifyImageAccessList      `json:"AccessList,omitempty" name:"AccessList"`
	SharedGroupList []*ModifyImageSharedGroupList `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
}

func (r *ModifyImageRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyImageResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *ModifyImageResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeImagesRequest struct {
	*ksyunhttp.BaseRequest
	Page                *int                    `json:"Page,omitempty" name:"Page"`
	PageSize            *int                    `json:"PageSize,omitempty" name:"PageSize"`
	ImageSource         *string                 `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageStatus         *string                 `json:"ImageStatus,omitempty" name:"ImageStatus"`
	ImageType           *string                 `json:"ImageType,omitempty" name:"ImageType"`
	ApplicationScenario *string                 `json:"ApplicationScenario,omitempty" name:"ApplicationScenario"`
	ImageId             []*string               `json:"ImageId,omitempty" name:"ImageId"`
	ImageName           *string                 `json:"ImageName,omitempty" name:"ImageName"`
	Filter              []*DescribeImagesFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *DescribeImagesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeImagesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageSet  []struct {
		ImageId             *string   `json:"ImageId" name:"ImageId"`
		ImageName           *string   `json:"ImageName" name:"ImageName"`
		ImageSource         *string   `json:"ImageSource" name:"ImageSource"`
		ImageType           *string   `json:"ImageType" name:"ImageType"`
		ImageFrame          []*string `json:"ImageFrame" name:"ImageFrame"`
		PythonVersion       *string   `json:"PythonVersion" name:"PythonVersion"`
		ApplicationScenario *string   `json:"ApplicationScenario" name:"ApplicationScenario"`
		CudaVersion         *string   `json:"CudaVersion" name:"CudaVersion"`
		ImageSize           *string   `json:"ImageSize" name:"ImageSize"`
		Description         *string   `json:"Description" name:"Description"`
		Namespace           *string   `json:"Namespace" name:"Namespace"`
		NamespacePermission *string   `json:"NamespacePermission" name:"NamespacePermission"`
		ImageRepo           *string   `json:"ImageRepo" name:"ImageRepo"`
		ImageVersion        *string   `json:"ImageVersion" name:"ImageVersion"`
		ImageDomain         *string   `json:"ImageDomain" name:"ImageDomain"`
		OfficialInstance    *string   `json:"OfficialInstance" name:"OfficialInstance"`
		ImagePermission     *string   `json:"ImagePermission" name:"ImagePermission"`
		AccessList          []struct {
			UserId     *string `json:"UserId" name:"UserId"`
			Permission *string `json:"Permission" name:"Permission"`
		} `json:"AccessList" name:"AccessList"`
		SharedGroupList []struct {
			AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
			Permission    *string `json:"Permission" name:"Permission"`
		} `json:"SharedGroupList" name:"SharedGroupList"`
		ImageStatus         *string `json:"ImageStatus" name:"ImageStatus"`
		ImageAbnormalReason *string `json:"ImageAbnormalReason" name:"ImageAbnormalReason"`
		ImageStatusName     *string `json:"ImageStatusName" name:"ImageStatusName"`
		CreateUser          *string `json:"CreateUser" name:"CreateUser"`
		CreateTime          *string `json:"CreateTime" name:"CreateTime"`
		UpdateTime          *string `json:"UpdateTime" name:"UpdateTime"`
	} `json:"ImageSet"`
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Page       *int `json:"Page" name:"Page"`
	PageSize   *int `json:"PageSize" name:"PageSize"`
}

func (r *DescribeImagesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeImagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateInferenceRequest struct {
	*ksyunhttp.BaseRequest
	InferenceName       *string                           `json:"InferenceName,omitempty" name:"InferenceName"`
	Description         *string                           `json:"Description,omitempty" name:"Description"`
	ResourcePoolId      *string                           `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	QueueName           *string                           `json:"QueueName,omitempty" name:"QueueName"`
	Replicas            *int                              `json:"Replicas,omitempty" name:"Replicas"`
	AccessType          *string                           `json:"AccessType,omitempty" name:"AccessType"`
	DeploymentType      *string                           `json:"DeploymentType,omitempty" name:"DeploymentType"`
	Engine              *string                           `json:"Engine,omitempty" name:"Engine"`
	ModelName           *string                           `json:"ModelName,omitempty" name:"ModelName"`
	CmdOptions          []*CreateInferenceCmdOptions      `json:"CmdOptions,omitempty" name:"CmdOptions"`
	ModelStorageEnabled *bool                             `json:"ModelStorageEnabled,omitempty" name:"ModelStorageEnabled"`
	ModelStoragePath    *string                           `json:"ModelStoragePath,omitempty" name:"ModelStoragePath"`
	EntryPoint          *string                           `json:"EntryPoint,omitempty" name:"EntryPoint"`
	ImageSource         *string                           `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageId             *string                           `json:"ImageId,omitempty" name:"ImageId"`
	ImageRegistryId     *string                           `json:"ImageRegistryId,omitempty" name:"ImageRegistryId"`
	ImageRepoId         *string                           `json:"ImageRepoId,omitempty" name:"ImageRepoId"`
	ImageTagId          *string                           `json:"ImageTagId,omitempty" name:"ImageTagId"`
	SubnetId            *string                           `json:"SubnetId,omitempty" name:"SubnetId"`
	Port                *int                              `json:"Port,omitempty" name:"Port"`
	Env                 []*CreateInferenceEnv             `json:"Env,omitempty" name:"Env"`
	GPUType             *string                           `json:"GPUType,omitempty" name:"GPUType"`
	GPUNum              *string                           `json:"GPUNum,omitempty" name:"GPUNum"`
	CPUNum              *int                              `json:"CPUNum,omitempty" name:"CPUNum"`
	Memory              *int                              `json:"Memory,omitempty" name:"Memory"`
	AutoScaleEnable     *bool                             `json:"AutoScaleEnable,omitempty" name:"AutoScaleEnable"`
	AutoScaleStrategy   *CreateInferenceAutoScaleStrategy `json:"AutoScaleStrategy,omitempty" name:"AutoScaleStrategy"`
	RunOnCPU            *bool                             `json:"RunOnCPU,omitempty" name:"RunOnCPU"`
	Distributed         *bool                             `json:"Distributed,omitempty" name:"Distributed"`
	NodeNum             *bool                             `json:"NodeNum,omitempty" name:"NodeNum"`
	StorageConfigs      []*CreateInferenceStorageConfigs  `json:"StorageConfigs,omitempty" name:"StorageConfigs"`
}

func (r *CreateInferenceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateInferenceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *CreateInferenceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateInferenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetInferenceModelsRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *GetInferenceModelsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetInferenceModelsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId       *string `json:"RequestId" name:"RequestId"`
	TotalCount      *int    `json:"TotalCount" name:"TotalCount"`
	InferenceModels []struct {
		Name        *string `json:"Name" name:"Name"`
		Group       *string `json:"Group" name:"Group"`
		StorageType *string `json:"StorageType" name:"StorageType"`
		Description *string `json:"Description" name:"Description"`
		PassParams  struct {
			GPUNum            *string `json:"GPUNum" name:"GPUNum"`
			CPUCore           *int    `json:"CPUCore" name:"CPUCore"`
			Memory            *int    `json:"Memory" name:"Memory"`
			SupportGPUNumList *string `json:"SupportGPUNumList" name:"SupportGPUNumList"`
			SupportSingleNode *bool   `json:"SupportSingleNode" name:"SupportSingleNode"`
			SupportMultiNode  *bool   `json:"SupportMultiNode" name:"SupportMultiNode"`
			SupportVLLM       *bool   `json:"SupportVLLM" name:"SupportVLLM"`
			SupportSGLang     *bool   `json:"SupportSGLang" name:"SupportSGLang"`
			SupportSGLangPD   *bool   `json:"SupportSGLangPD" name:"SupportSGLangPD"`
			SupportOpenPi     *bool   `json:"SupportOpenPi" name:"SupportOpenPi"`
		} `json:"PassParams" name:"PassParams"`
		CreateTime *string `json:"CreateTime" name:"CreateTime"`
		UpdateTime *string `json:"UpdateTime" name:"UpdateTime"`
	} `json:"InferenceModels"`
}

func (r *GetInferenceModelsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetInferenceModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetInferenceLogsRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId  *string `json:"InferenceId,omitempty" name:"InferenceId"`
	PodName      *string `json:"PodName,omitempty" name:"PodName"`
	SinceSeconds *int    `json:"SinceSeconds,omitempty" name:"SinceSeconds"`
	TailLines    *int    `json:"TailLines,omitempty" name:"TailLines"`
}

func (r *GetInferenceLogsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetInferenceLogsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	PodLogs   *string `json:"PodLogs" name:"PodLogs"`
}

func (r *GetInferenceLogsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetInferenceLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopNotebookRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId *string `json:"NotebookId,omitempty" name:"NotebookId"`
}

func (r *StopNotebookRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopNotebookResponse struct {
	*ksyunhttp.BaseResponse
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
	RequestId  *string `json:"RequestId" name:"RequestId"`
}

func (r *StopNotebookResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartNotebookRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId *string `json:"NotebookId,omitempty" name:"NotebookId"`
}

func (r *StartNotebookRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StartNotebookResponse struct {
	*ksyunhttp.BaseResponse
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
	RequestId  *string `json:"RequestId" name:"RequestId"`
}

func (r *StartNotebookResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartNotebookResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetWebIdeUrlRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId       *string `json:"NotebookId,omitempty" name:"NotebookId"`
	ExpirationMinute *string `json:"ExpirationMinute,omitempty" name:"ExpirationMinute"`
}

func (r *GetWebIdeUrlRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetWebIdeUrlResponse struct {
	*ksyunhttp.BaseResponse
	JupyterWebUrl *string `json:"JupyterWebUrl" name:"JupyterWebUrl"`
	VscodeWebUrl  *string `json:"VscodeWebUrl" name:"VscodeWebUrl"`
	NotebookId    *string `json:"NotebookId" name:"NotebookId"`
	RequestId     *string `json:"RequestId" name:"RequestId"`
}

func (r *GetWebIdeUrlResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetWebIdeUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNotebookEventsRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId *string `json:"NotebookId,omitempty" name:"NotebookId"`
	Sort       *string `json:"Sort,omitempty" name:"Sort"`
	SortKey    *string `json:"SortKey,omitempty" name:"SortKey"`
}

func (r *DescribeNotebookEventsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeNotebookEventsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	DataSet   []struct {
		FirstSeen *string `json:"FirstSeen" name:"FirstSeen"`
		LastSeen  *string `json:"LastSeen" name:"LastSeen"`
		Type      *string `json:"Type" name:"Type"`
		Object    struct {
			Kind *string `json:"Kind" name:"Kind"`
			Name *string `json:"Name" name:"Name"`
		} `json:"Object" name:"Object"`
		Reason  *string `json:"Reason" name:"Reason"`
		Message *string `json:"Message" name:"Message"`
		Source  struct {
			Component *string `json:"Component" name:"Component"`
		} `json:"Source" name:"Source"`
		Count *int `json:"Count" name:"Count"`
	} `json:"DataSet"`
}

func (r *DescribeNotebookEventsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNotebookEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNotebookLogRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId   *string `json:"NotebookId,omitempty" name:"NotebookId"`
	SinceSeconds *int    `json:"SinceSeconds,omitempty" name:"SinceSeconds"`
	TailLines    *string `json:"TailLines,omitempty" name:"TailLines"`
}

func (r *DescribeNotebookLogRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeNotebookLogResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	PodLogs   *string `json:"PodLogs" name:"PodLogs"`
}

func (r *DescribeNotebookLogResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNotebookLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyComponentsRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string   `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	Components     []*string `json:"Components,omitempty" name:"Components"`
}

func (r *ModifyComponentsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyComponentsResponse struct {
	*ksyunhttp.BaseResponse
	ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
	RequestId      *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyComponentsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyComponentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetInferenceAutoScaleStrategyRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
}

func (r *GetInferenceAutoScaleStrategyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetInferenceAutoScaleStrategyResponse struct {
	*ksyunhttp.BaseResponse
	AutoScaleStrategy struct {
		Mode           *string `json:"Mode" name:"Mode"`
		MetricStrategy struct {
			CpuUtilization *int `json:"CpuUtilization" name:"CpuUtilization"`
			MemUtilization *int `json:"MemUtilization" name:"MemUtilization"`
			MinReplicas    *int `json:"MinReplicas" name:"MinReplicas"`
			MaxReplicas    *int `json:"MaxReplicas" name:"MaxReplicas"`
		} `json:"MetricStrategy" name:"MetricStrategy"`
	} `json:"AutoScaleStrategy"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *GetInferenceAutoScaleStrategyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetInferenceAutoScaleStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyTerminatePolicyRequest struct {
	*ksyunhttp.BaseRequest
	Name              *string                             `json:"Name,omitempty" name:"Name"`
	InstanceIds       []*string                           `json:"InstanceIds,omitempty" name:"InstanceIds"`
	UseRatePolicy     *ModifyTerminatePolicyUseRatePolicy `json:"UseRatePolicy,omitempty" name:"UseRatePolicy"`
	TerminatePolicyId *string                             `json:"TerminatePolicyId,omitempty" name:"TerminatePolicyId"`
}

func (r *ModifyTerminatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyTerminatePolicyResponse struct {
	*ksyunhttp.BaseResponse
	TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
	RequestId         *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyTerminatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyTerminatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTerminatePolicyRequest struct {
	*ksyunhttp.BaseRequest
	QueueId           *string                          `json:"QueueId,omitempty" name:"QueueId"`
	TerminatePolicyId []*string                        `json:"TerminatePolicyId,omitempty" name:"TerminatePolicyId"`
	CreateUser        *string                          `json:"CreateUser,omitempty" name:"CreateUser"`
	Filter            []*DescribeTerminatePolicyFilter `json:"Filter,omitempty" name:"Filter"`
	PageSize          *int                             `json:"PageSize,omitempty" name:"PageSize"`
	Page              *int                             `json:"Page,omitempty" name:"Page"`
}

func (r *DescribeTerminatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTerminatePolicyResponse struct {
	*ksyunhttp.BaseResponse
	RequestId        *string `json:"RequestId" name:"RequestId"`
	TerminatePolices []struct {
		Name                  *string   `json:"Name" name:"Name"`
		QueueId               *string   `json:"QueueId" name:"QueueId"`
		TerminatePolicyType   *string   `json:"TerminatePolicyType" name:"TerminatePolicyType"`
		TerminatePolicyTarget *string   `json:"TerminatePolicyTarget" name:"TerminatePolicyTarget"`
		InstanceIds           []*string `json:"InstanceIds" name:"InstanceIds"`
		UseRatePolicy         struct {
			Cpu    *string `json:"Cpu" name:"Cpu"`
			Memory *string `json:"Memory" name:"Memory"`
			Gpu    *string `json:"Gpu" name:"Gpu"`
			Hour   *int    `json:"Hour" name:"Hour"`
		} `json:"UseRatePolicy" name:"UseRatePolicy"`
		TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
		CreateUser        *string `json:"CreateUser" name:"CreateUser"`
		CreateTime        *string `json:"CreateTime" name:"CreateTime"`
		UpdateTime        *string `json:"UpdateTime" name:"UpdateTime"`
		CreateUserName    *string `json:"CreateUserName" name:"CreateUserName"`
	} `json:"TerminatePolices"`
	PageSize   *int `json:"PageSize" name:"PageSize"`
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Page       *int `json:"Page" name:"Page"`
}

func (r *DescribeTerminatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTerminatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateTerminatePolicyRequest struct {
	*ksyunhttp.BaseRequest
	Name                  *string                             `json:"Name,omitempty" name:"Name"`
	QueueId               *string                             `json:"QueueId,omitempty" name:"QueueId"`
	TerminatePolicyType   *string                             `json:"TerminatePolicyType,omitempty" name:"TerminatePolicyType"`
	TerminatePolicyTarget *string                             `json:"TerminatePolicyTarget,omitempty" name:"TerminatePolicyTarget"`
	InstanceIds           []*string                           `json:"InstanceIds,omitempty" name:"InstanceIds"`
	UseRatePolicy         *CreateTerminatePolicyUseRatePolicy `json:"UseRatePolicy,omitempty" name:"UseRatePolicy"`
}

func (r *CreateTerminatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateTerminatePolicyResponse struct {
	*ksyunhttp.BaseResponse
	TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
	RequestId         *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateTerminatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateTerminatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteTerminatePolicyRequest struct {
	*ksyunhttp.BaseRequest
	TerminatePolicyId *string `json:"TerminatePolicyId,omitempty" name:"TerminatePolicyId"`
}

func (r *DeleteTerminatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteTerminatePolicyResponse struct {
	*ksyunhttp.BaseResponse
	TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
	RequestId         *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteTerminatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteTerminatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopNotebookSavingImageRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId *string `json:"NotebookId,omitempty" name:"NotebookId"`
}

func (r *StopNotebookSavingImageRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopNotebookSavingImageResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
}

func (r *StopNotebookSavingImageResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopNotebookSavingImageResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableApikeyStatusRequest struct {
	*ksyunhttp.BaseRequest
	KeyId  *string `json:"KeyId,omitempty" name:"KeyId"`
	Status *string `json:"Status,omitempty" name:"Status"`
}

func (r *EnableApikeyStatusRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableApikeyStatusResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *EnableApikeyStatusResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableApikeyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyApikeyRequest struct {
	*ksyunhttp.BaseRequest
	KeyId                         *string                   `json:"KeyId,omitempty" name:"KeyId"`
	Name                          *string                   `json:"Name,omitempty" name:"Name"`
	Description                   *string                   `json:"Description,omitempty" name:"Description"`
	AssociatedModelIds            []*string                 `json:"AssociatedModelIds,omitempty" name:"AssociatedModelIds"`
	AllAssociatedModel            *bool                     `json:"AllAssociatedModel,omitempty" name:"AllAssociatedModel"`
	AllowEndpoints                []*string                 `json:"AllowEndpoints,omitempty" name:"AllowEndpoints"`
	AllAssociatedProjectResources *bool                     `json:"AllAssociatedProjectResources,omitempty" name:"AllAssociatedProjectResources"`
	AllAssociatedEndpoint         *bool                     `json:"AllAssociatedEndpoint,omitempty" name:"AllAssociatedEndpoint"`
	LowPriceModels                []*string                 `json:"LowPriceModels,omitempty" name:"LowPriceModels"`
	HighPriceModels               []*string                 `json:"HighPriceModels,omitempty" name:"HighPriceModels"`
	OffpeakModels                 []*string                 `json:"OffpeakModels,omitempty" name:"OffpeakModels"`
	CostQuotas                    []*ModifyApikeyCostQuotas `json:"CostQuotas,omitempty" name:"CostQuotas"`
}

func (r *ModifyApikeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyApikeyResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyApikeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyApikeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ActivateApiServiceRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *ActivateApiServiceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ActivateApiServiceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Success   *bool   `json:"Success" name:"Success"`
	Error     struct {
		Code    *string `json:"Code" name:"Code"`
		Message *string `json:"Message" name:"Message"`
	} `json:"Error"`
}

func (r *ActivateApiServiceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ActivateApiServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteApikeyRequest struct {
	*ksyunhttp.BaseRequest
	KeyId *string `json:"KeyId,omitempty" name:"KeyId"`
}

func (r *DeleteApikeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteApikeyResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteApikeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteApikeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeModelsRequest struct {
	*ksyunhttp.BaseRequest
	Marker              *int      `json:"Marker,omitempty" name:"Marker"`
	MaxResults          *int      `json:"MaxResults,omitempty" name:"MaxResults"`
	ModelCategory       []*string `json:"ModelCategory,omitempty" name:"ModelCategory"`
	Provider            []*string `json:"Provider,omitempty" name:"Provider"`
	ContextLength       []*int    `json:"ContextLength,omitempty" name:"ContextLength"`
	ModelName           *string   `json:"ModelName,omitempty" name:"ModelName"`
	Capabilities        []*string `json:"Capabilities,omitempty" name:"Capabilities"`
	Status              *int      `json:"Status,omitempty" name:"Status"`
	ContextLengthRanges []*string `json:"ContextLengthRanges,omitempty" name:"ContextLengthRanges"`
}

func (r *DescribeModelsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeModelsResponse struct {
	*ksyunhttp.BaseResponse
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Marker     *int `json:"Marker" name:"Marker"`
	MaxResults *int `json:"MaxResults" name:"MaxResults"`
	Data       []struct {
		ModelId     *string   `json:"ModelId" name:"ModelId"`
		ModelName   *string   `json:"ModelName" name:"ModelName"`
		Description *string   `json:"Description" name:"Description"`
		IconUrl     *string   `json:"IconUrl" name:"IconUrl"`
		Tags        []*string `json:"Tags" name:"Tags"`
		UpdateTime  *int64    `json:"UpdateTime" name:"UpdateTime"`
		CodeCase    struct {
			VideoModel    *bool     `json:"VideoModel" name:"VideoModel"`
			Batch         *bool     `json:"Batch" name:"Batch"`
			ModelKind     *int      `json:"ModelKind" name:"ModelKind"`
			InputType     []*string `json:"InputType" name:"InputType"`
			OutputType    []*string `json:"OutputType" name:"OutputType"`
			SupportTryout *string   `json:"SupportTryout" name:"SupportTryout"`
			ContextLength *string   `json:"ContextLength" name:"ContextLength"`
			MeteringMode  *string   `json:"MeteringMode" name:"MeteringMode"`
		} `json:"CodeCase" name:"CodeCase"`
		IsOverFreeDisable *bool   `json:"IsOverFreeDisable" name:"IsOverFreeDisable"`
		FreeTotalQuota    *int64  `json:"FreeTotalQuota" name:"FreeTotalQuota"`
		FreeUsedQuota     *int64  `json:"FreeUsedQuota" name:"FreeUsedQuota"`
		Tpm               *int    `json:"Tpm" name:"Tpm"`
		Rpm               *int    `json:"Rpm" name:"Rpm"`
		ActiveStatus      *int    `json:"ActiveStatus" name:"ActiveStatus"`
		ModelType         *string `json:"ModelType" name:"ModelType"`
		Provider          *string `json:"Provider" name:"Provider"`
	} `json:"Data"`
}

func (r *DescribeModelsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApikeyRequest struct {
	*ksyunhttp.BaseRequest
	Name                          *string                   `json:"Name,omitempty" name:"Name"`
	Description                   *string                   `json:"Description,omitempty" name:"Description"`
	ProjectId                     *int64                    `json:"ProjectId,omitempty" name:"ProjectId"`
	AssociatedModelIds            []*string                 `json:"AssociatedModelIds,omitempty" name:"AssociatedModelIds"`
	AllAssociatedModel            *bool                     `json:"AllAssociatedModel,omitempty" name:"AllAssociatedModel"`
	AllowedIps                    []*string                 `json:"AllowedIps,omitempty" name:"AllowedIps"`
	AllowEndpoints                []*string                 `json:"AllowEndpoints,omitempty" name:"AllowEndpoints"`
	AllAssociatedEndpoint         *bool                     `json:"AllAssociatedEndpoint,omitempty" name:"AllAssociatedEndpoint"`
	AllAssociatedProjectResources *bool                     `json:"AllAssociatedProjectResources,omitempty" name:"AllAssociatedProjectResources"`
	LowPriceModels                []*string                 `json:"LowPriceModels,omitempty" name:"LowPriceModels"`
	HighPriceModels               []*string                 `json:"HighPriceModels,omitempty" name:"HighPriceModels"`
	OffpeakModels                 []*string                 `json:"OffpeakModels,omitempty" name:"OffpeakModels"`
	CostQuotas                    []*CreateApikeyCostQuotas `json:"CostQuotas,omitempty" name:"CostQuotas"`
}

func (r *CreateApikeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateApikeyResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateApikeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateApikeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetModelDetailRequest struct {
	*ksyunhttp.BaseRequest
	ModelId *string `json:"ModelId,omitempty" name:"ModelId"`
}

func (r *GetModelDetailRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetModelDetailResponse struct {
	*ksyunhttp.BaseResponse
	ModelApiModelDataWebResp struct {
		ModelId     *string   `json:"ModelId" name:"ModelId"`
		ModelName   *string   `json:"ModelName" name:"ModelName"`
		Description *string   `json:"Description" name:"Description"`
		IconUrl     *string   `json:"IconUrl" name:"IconUrl"`
		Tags        []*string `json:"Tags" name:"Tags"`
		UpdateTime  *int64    `json:"UpdateTime" name:"UpdateTime"`
		CodeCase    struct {
			BaseUrl                  *string `json:"BaseUrl" name:"BaseUrl"`
			Model                    *string `json:"Model" name:"Model"`
			RestApiExternalbaseUrl   *string `json:"RestApiExternalbaseUrl" name:"RestApiExternalbaseUrl"`
			RestApiInternalbaseUrl   *string `json:"RestApiInternalbaseUrl" name:"RestApiInternalbaseUrl"`
			OpenSdkExternalbaseUrl   *string `json:"OpenSdkExternalbaseUrl" name:"OpenSdkExternalbaseUrl"`
			OpenSdkInternalbaseUrl   *string `json:"OpenSdkInternalbaseUrl" name:"OpenSdkInternalbaseUrl"`
			VideoModel               *bool   `json:"VideoModel" name:"VideoModel"`
			FunctionCall             *bool   `json:"FunctionCall" name:"FunctionCall"`
			StructuredOutput         *bool   `json:"StructuredOutput" name:"StructuredOutput"`
			InternetSearch           *bool   `json:"InternetSearch" name:"InternetSearch"`
			DeepThinking             *bool   `json:"DeepThinking" name:"DeepThinking"`
			Batch                    *bool   `json:"Batch" name:"Batch"`
			CacheContext             *bool   `json:"CacheContext" name:"CacheContext"`
			ModelProvider            *string `json:"ModelProvider" name:"ModelProvider"`
			OnlineCalculateInput     *string `json:"OnlineCalculateInput" name:"OnlineCalculateInput"`
			OnlineCalculateOutput    *string `json:"OnlineCalculateOutput" name:"OnlineCalculateOutput"`
			BatchCalculateInput      *string `json:"BatchCalculateInput" name:"BatchCalculateInput"`
			BatchCalculateOutput     *string `json:"BatchCalculateOutput" name:"BatchCalculateOutput"`
			OnlineCalculateRight     *string `json:"OnlineCalculateRight" name:"OnlineCalculateRight"`
			BatchCalculateCacheRight *string `json:"BatchCalculateCacheRight" name:"BatchCalculateCacheRight"`
			RpmLimit                 *string `json:"RpmLimit" name:"RpmLimit"`
			TpmLimit                 *string `json:"TpmLimit" name:"TpmLimit"`
			ContextLength            *string `json:"ContextLength" name:"ContextLength"`
			InputMaxLength           *string `json:"InputMaxLength" name:"InputMaxLength"`
			OutputMaxLength          *string `json:"OutputMaxLength" name:"OutputMaxLength"`
			DeepThinkMaxLength       *string `json:"DeepThinkMaxLength" name:"DeepThinkMaxLength"`
			VideoGeneration          *bool   `json:"VideoGeneration" name:"VideoGeneration"`
			ImageToVideo             *bool   `json:"ImageToVideo" name:"ImageToVideo"`
			VideoModelModeSet        []struct {
				VideoModelMode  *string `json:"VideoModelMode" name:"VideoModelMode"`
				VideoModelPrice *string `json:"VideoModelPrice" name:"VideoModelPrice"`
				Resolution      *string `json:"Resolution" name:"Resolution"`
				FrameRate       *string `json:"FrameRate" name:"FrameRate"`
				Duration        *string `json:"Duration" name:"Duration"`
				Concurrency     *string `json:"Concurrency" name:"Concurrency"`
			} `json:"VideoModelModeSet"`
			SingleExternalUrl  *string   `json:"SingleExternalUrl" name:"SingleExternalUrl"`
			SingleInternalUrl  *string   `json:"SingleInternalUrl" name:"SingleInternalUrl"`
			DeepThinkingSwitch *bool     `json:"DeepThinkingSwitch" name:"DeepThinkingSwitch"`
			ImageModelModeMap  *string   `json:"ImageModelModeMap" name:"ImageModelModeMap"`
			InputType          []*string `json:"InputType" name:"InputType"`
			OutputType         []*string `json:"OutputType" name:"OutputType"`
			SupportTryout      *string   `json:"SupportTryout" name:"SupportTryout"`
			TextToSpeech       *bool     `json:"TextToSpeech" name:"TextToSpeech"`
			VoicePrice         *string   `json:"VoicePrice" name:"VoicePrice"`
			PricingRules       struct {
				OnlineCalculateDisplayCache []struct {
				} `json:"OnlineCalculateDisplayCache" name:"OnlineCalculateDisplayCache"`
			} `json:"PricingRules"`
		} `json:"CodeCase" name:"CodeCase"`
		RequestId    *string `json:"RequestId" name:"RequestId"`
		ActiveStatus *int    `json:"ActiveStatus" name:"ActiveStatus"`
		ExtraFields  *string `json:"ExtraFields" name:"ExtraFields"`
	} `json:"ModelApiModelDataWebResp"`
}

func (r *GetModelDetailResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetModelDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeApikeysRequest struct {
	*ksyunhttp.BaseRequest
	Marker            *int      `json:"Marker,omitempty" name:"Marker"`
	MaxResults        *int      `json:"MaxResults,omitempty" name:"MaxResults"`
	AssociatedModelId []*string `json:"AssociatedModelId,omitempty" name:"AssociatedModelId"`
	Status            []*string `json:"Status,omitempty" name:"Status"`
	Namekeyword       *string   `json:"Namekeyword,omitempty" name:"Namekeyword"`
	DefaultKey        *bool     `json:"DefaultKey,omitempty" name:"DefaultKey"`
	SelfCreated       *bool     `json:"SelfCreated,omitempty" name:"SelfCreated"`
	SortOrder         *string   `json:"SortOrder,omitempty" name:"SortOrder"`
}

func (r *DescribeApikeysRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeApikeysResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      []struct {
		KeyId              *string   `json:"KeyId" name:"KeyId"`
		KeyValue           *string   `json:"KeyValue" name:"KeyValue"`
		AssociatedModelIds []*string `json:"AssociatedModelIds" name:"AssociatedModelIds"`
		Name               *string   `json:"Name" name:"Name"`
		Description        *string   `json:"Description" name:"Description"`
		Status             *string   `json:"Status" name:"Status"`
		CreateTimestamp    *int64    `json:"CreateTimestamp" name:"CreateTimestamp"`
		ProjectId          *string   `json:"ProjectId" name:"ProjectId"`
		ProjectName        *string   `json:"ProjectName" name:"ProjectName"`
		CreateUserId       *string   `json:"CreateUserId" name:"CreateUserId"`
		CreateUserName     *string   `json:"CreateUserName" name:"CreateUserName"`
		AssociatedModels   []struct {
			ModelId   *string `json:"ModelId" name:"ModelId"`
			ModelName *string `json:"ModelName" name:"ModelName"`
		} `json:"AssociatedModels" name:"AssociatedModels"`
		AllAssociatedModel            *bool     `json:"AllAssociatedModel" name:"AllAssociatedModel"`
		AllowedIps                    []*string `json:"AllowedIps" name:"AllowedIps"`
		AllAssociatedEndpoint         *bool     `json:"AllAssociatedEndpoint" name:"AllAssociatedEndpoint"`
		AllowEndpoints                []*string `json:"AllowEndpoints" name:"AllowEndpoints"`
		AllAssociatedProjectResources *bool     `json:"AllAssociatedProjectResources" name:"AllAssociatedProjectResources"`
		HighPriceModels               []*string `json:"HighPriceModels" name:"HighPriceModels"`
		LowPriceModels                []*string `json:"LowPriceModels" name:"LowPriceModels"`
		QuotaLimit                    *string   `json:"QuotaLimit" name:"QuotaLimit"`
		QuotaType                     *string   `json:"QuotaType" name:"QuotaType"`
		QuotaPeriodValue              *string   `json:"QuotaPeriodValue" name:"QuotaPeriodValue"`
		QuotaStartTime                *string   `json:"QuotaStartTime" name:"QuotaStartTime"`
		QuotaStatus                   *string   `json:"QuotaStatus" name:"QuotaStatus"`
		UsedQuota                     *string   `json:"UsedQuota" name:"UsedQuota"`
		OffpeakModels                 []*string `json:"OffpeakModels" name:"OffpeakModels"`
		CostQuotas                    []struct {
			QuotaType      *string `json:"QuotaType" name:"QuotaType"`
			QuotaLimit     *string `json:"QuotaLimit" name:"QuotaLimit"`
			PeriodValue    *string `json:"PeriodValue" name:"PeriodValue"`
			StartTime      *string `json:"StartTime" name:"StartTime"`
			Status         *int    `json:"Status" name:"Status"`
			AlertEnabled   *bool   `json:"AlertEnabled" name:"AlertEnabled"`
			AlertThreshold *int    `json:"AlertThreshold" name:"AlertThreshold"`
			UsagePercent   *int    `json:"UsagePercent" name:"UsagePercent"`
		} `json:"CostQuotas" name:"CostQuotas"`
	} `json:"Data"`
	Marker     *int `json:"Marker" name:"Marker"`
	MaxResults *int `json:"MaxResults" name:"MaxResults"`
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
}

func (r *DescribeApikeysResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeApikeysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryTokenDataRequest struct {
	*ksyunhttp.BaseRequest
	StartTimestamp *int64  `json:"StartTimestamp,omitempty" name:"StartTimestamp"`
	EndTimestamp   *int64  `json:"EndTimestamp,omitempty" name:"EndTimestamp"`
	LastKey        *string `json:"LastKey,omitempty" name:"LastKey"`
	MaxResults     *int    `json:"MaxResults,omitempty" name:"MaxResults"`
	ModelKeyword   *string `json:"ModelKeyword,omitempty" name:"ModelKeyword"`
	Keyword        *string `json:"Keyword,omitempty" name:"Keyword"`
	GroupBy        *string `json:"GroupBy,omitempty" name:"GroupBy"`
	ReasoningType  *string `json:"ReasoningType,omitempty" name:"ReasoningType"`
	Marker         *int    `json:"Marker,omitempty" name:"Marker"`
	ModelName      *string `json:"ModelName,omitempty" name:"ModelName"`
	SortField      *string `json:"SortField,omitempty" name:"SortField"`
	SortOrder      *string `json:"SortOrder,omitempty" name:"SortOrder"`
	KeyId          *string `json:"KeyId,omitempty" name:"KeyId"`
}

func (r *QueryTokenDataRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type QueryTokenDataResponse struct {
	*ksyunhttp.BaseResponse
	TotalCount     *int64  `json:"TotalCount" name:"TotalCount"`
	LastKey        *string `json:"LastKey" name:"LastKey"`
	SumInputToken  *int64  `json:"SumInputToken" name:"SumInputToken"`
	SumOutputToken *int64  `json:"SumOutputToken" name:"SumOutputToken"`
	SumTotalToken  *int64  `json:"SumTotalToken" name:"SumTotalToken"`
	Data           []struct {
		Model                      *string  `json:"Model" name:"Model"`
		InputToken                 *int64   `json:"InputToken" name:"InputToken"`
		OutputToken                *int64   `json:"OutputToken" name:"OutputToken"`
		TotalToken                 *int64   `json:"TotalToken" name:"TotalToken"`
		TotalCacheToken            *int64   `json:"TotalCacheToken" name:"TotalCacheToken"`
		TotalCacheMissToken        *int64   `json:"TotalCacheMissToken" name:"TotalCacheMissToken"`
		TotalWebSearch             *int64   `json:"TotalWebSearch" name:"TotalWebSearch"`
		TotalImageCount            *int64   `json:"TotalImageCount" name:"TotalImageCount"`
		TotalVideoDuration         *int64   `json:"TotalVideoDuration" name:"TotalVideoDuration"`
		TotalWebParser             *int64   `json:"TotalWebParser" name:"TotalWebParser"`
		GroupByValue               *string  `json:"GroupByValue" name:"GroupByValue"`
		TotalInputImageCount       *int64   `json:"TotalInputImageCount" name:"TotalInputImageCount"`
		TotalVideoDuration         *float64 `json:"TotalVideoDuration" name:"TotalVideoDuration"`
		TotalCacheAudioToken       *int64   `json:"TotalCacheAudioToken" name:"TotalCacheAudioToken"`
		TotalCacheImageToken       *int64   `json:"TotalCacheImageToken" name:"TotalCacheImageToken"`
		TotalEphemeralCacheToken   *int64   `json:"TotalEphemeralCacheToken" name:"TotalEphemeralCacheToken"`
		TotalCacheMissAudioToken   *int64   `json:"TotalCacheMissAudioToken" name:"TotalCacheMissAudioToken"`
		TotalCacheMissImageToken   *int64   `json:"TotalCacheMissImageToken" name:"TotalCacheMissImageToken"`
		TotalVoiceWordCount        *int64   `json:"TotalVoiceWordCount" name:"TotalVoiceWordCount"`
		TotalImageOutputToken      *int64   `json:"TotalImageOutputToken" name:"TotalImageOutputToken"`
		TotalTextOutputToken       *int64   `json:"TotalTextOutputToken" name:"TotalTextOutputToken"`
		TotalCreationCache5mToken  *int64   `json:"TotalCreationCache5mToken" name:"TotalCreationCache5mToken"`
		TotalCreationCache1hToken  *int64   `json:"TotalCreationCache1hToken" name:"TotalCreationCache1hToken"`
		TotalCreationCache30mToken *int64   `json:"TotalCreationCache30mToken" name:"TotalCreationCache30mToken"`
		TotalCreationCache12hToken *int64   `json:"TotalCreationCache12hToken" name:"TotalCreationCache12hToken"`
	} `json:"Data"`
	SumTotalCacheToken            *int64 `json:"SumTotalCacheToken" name:"SumTotalCacheToken"`
	SumTotalCacheMissToken        *int64 `json:"SumTotalCacheMissToken" name:"SumTotalCacheMissToken"`
	SumTotalWebSearch             *int64 `json:"SumTotalWebSearch" name:"SumTotalWebSearch"`
	SumTotalImageCount            *int64 `json:"SumTotalImageCount" name:"SumTotalImageCount"`
	SumTotalVideoDuration         *int64 `json:"SumTotalVideoDuration" name:"SumTotalVideoDuration"`
	SumTotalWebParser             *int64 `json:"SumTotalWebParser" name:"SumTotalWebParser"`
	SumTotalCacheAudioToken       *int64 `json:"SumTotalCacheAudioToken" name:"SumTotalCacheAudioToken"`
	SumTotalCacheImageToken       *int64 `json:"SumTotalCacheImageToken" name:"SumTotalCacheImageToken"`
	SumTotalEphemeralCacheToken   *int64 `json:"SumTotalEphemeralCacheToken" name:"SumTotalEphemeralCacheToken"`
	SumTotalCacheMissAudioToken   *int64 `json:"SumTotalCacheMissAudioToken" name:"SumTotalCacheMissAudioToken"`
	SumTotalCacheMissImageToken   *int64 `json:"SumTotalCacheMissImageToken" name:"SumTotalCacheMissImageToken"`
	SumTotalVoiceWordCount        *int64 `json:"SumTotalVoiceWordCount" name:"SumTotalVoiceWordCount"`
	SumTotalImageOutputToken      *int64 `json:"SumTotalImageOutputToken" name:"SumTotalImageOutputToken"`
	SumTotalCreationCache5mToken  *int64 `json:"SumTotalCreationCache5mToken" name:"SumTotalCreationCache5mToken"`
	SumTotalCreationCache1hToken  *int64 `json:"SumTotalCreationCache1hToken" name:"SumTotalCreationCache1hToken"`
	SumTotalCreationCache30mToken *int64 `json:"SumTotalCreationCache30mToken" name:"SumTotalCreationCache30mToken"`
	SumTotalCreationCache12hToken *int64 `json:"SumTotalCreationCache12hToken" name:"SumTotalCreationCache12hToken"`
}

func (r *QueryTokenDataResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryTokenDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetApiServiceRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *GetApiServiceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetApiServiceResponse struct {
	*ksyunhttp.BaseResponse
	Status    *int    `json:"Status" name:"Status"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *GetApiServiceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetApiServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetBatchInferenceJobsFinalResultDownloadUrlRequest struct {
	*ksyunhttp.BaseRequest
	BatchId *string `json:"BatchId,omitempty" name:"BatchId"`
}

func (r *GetBatchInferenceJobsFinalResultDownloadUrlRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetBatchInferenceJobsFinalResultDownloadUrlResponse struct {
	*ksyunhttp.BaseResponse
	DownloadUrl *string `json:"DownloadUrl" name:"DownloadUrl"`
}

func (r *GetBatchInferenceJobsFinalResultDownloadUrlResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetBatchInferenceJobsFinalResultDownloadUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInferenceJobsKs3AuthInfoRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *DescribeInferenceJobsKs3AuthInfoRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeInferenceJobsKs3AuthInfoResponse struct {
	*ksyunhttp.BaseResponse
	Id             *string `json:"Id" name:"Id"`
	Ak             *string `json:"Ak" name:"Ak"`
	Sk             *string `json:"Sk" name:"Sk"`
	NeedCreateRole *bool   `json:"NeedCreateRole" name:"NeedCreateRole"`
}

func (r *DescribeInferenceJobsKs3AuthInfoResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInferenceJobsKs3AuthInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopBatchInferenceJobRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *StopBatchInferenceJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopBatchInferenceJobResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *StopBatchInferenceJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopBatchInferenceJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateBatchInferenceJobRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *CreateBatchInferenceJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateBatchInferenceJobResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateBatchInferenceJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateBatchInferenceJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyBatchInferenceJobRequest struct {
	*ksyunhttp.BaseRequest
	BatchId *string `json:"BatchId,omitempty" name:"BatchId"`
	JobName *string `json:"JobName,omitempty" name:"JobName"`
	JobDesc *string `json:"JobDesc,omitempty" name:"JobDesc"`
}

func (r *ModifyBatchInferenceJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyBatchInferenceJobResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyBatchInferenceJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyBatchInferenceJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeBatchInferenceJobsRequest struct {
	*ksyunhttp.BaseRequest
	Marker         *int      `json:"Marker,omitempty" name:"Marker"`
	MaxResults     *int      `json:"MaxResults,omitempty" name:"MaxResults"`
	JobNameKeyword *string   `json:"JobNameKeyword,omitempty" name:"JobNameKeyword"`
	Status         []*string `json:"Status,omitempty" name:"Status"`
	BatchId        *string   `json:"BatchId,omitempty" name:"BatchId"`
}

func (r *DescribeBatchInferenceJobsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeBatchInferenceJobsResponse struct {
	*ksyunhttp.BaseResponse
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Marker     *int `json:"Marker" name:"Marker"`
	MaxResults *int `json:"MaxResults" name:"MaxResults"`
	Data       []struct {
		BatchId        *string `json:"BatchId" name:"BatchId"`
		JobName        *string `json:"JobName" name:"JobName"`
		JobDesc        *string `json:"JobDesc" name:"JobDesc"`
		Status         *string `json:"Status" name:"Status"`
		CreateTime     *int64  `json:"CreateTime" name:"CreateTime"`
		CreateUserName *string `json:"CreateUserName" name:"CreateUserName"`
		JobMetadata    struct {
			Total            *int    `json:"Total" name:"Total"`
			Executed         *int    `json:"Executed" name:"Executed"`
			ApikeyId         *string `json:"ApikeyId" name:"ApikeyId"`
			Model            *string `json:"Model" name:"Model"`
			ExecuteTimeoutMs *int64  `json:"ExecuteTimeoutMs" name:"ExecuteTimeoutMs"`
			InputDataType    *string `json:"InputDataType" name:"InputDataType"`
			Ks3Region        *string `json:"Ks3Region" name:"Ks3Region"`
			InBucket         *string `json:"InBucket" name:"InBucket"`
			OutBucket        *string `json:"OutBucket" name:"OutBucket"`
			InObjectName     *string `json:"InObjectName" name:"InObjectName"`
			OutObjectName    *string `json:"OutObjectName" name:"OutObjectName"`
			FailReasonCode   *string `json:"FailReasonCode" name:"FailReasonCode"`
			FailReason       *string `json:"FailReason" name:"FailReason"`
			FailReasonDesc   *string `json:"FailReasonDesc" name:"FailReasonDesc"`
		} `json:"JobMetadata" name:"JobMetadata"`
	} `json:"Data"`
}

func (r *DescribeBatchInferenceJobsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeBatchInferenceJobsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteBatchInferenceJobRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *DeleteBatchInferenceJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteBatchInferenceJobResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteBatchInferenceJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteBatchInferenceJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableModelsRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *EnableModelsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableModelsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Success   *bool   `json:"Success" name:"Success"`
}

func (r *EnableModelsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeModelQuotasRequest struct {
	*ksyunhttp.BaseRequest
	Marker     *int    `json:"Marker,omitempty" name:"Marker"`
	MaxResults *int    `json:"MaxResults,omitempty" name:"MaxResults"`
	Keyword    *string `json:"Keyword,omitempty" name:"Keyword"`
	Type       *string `json:"Type,omitempty" name:"Type"`
}

func (r *DescribeModelQuotasRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeModelQuotasResponse struct {
	*ksyunhttp.BaseResponse
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Marker     *int `json:"Marker" name:"Marker"`
	MaxResults *int `json:"MaxResults" name:"MaxResults"`
	Data       []struct {
		ModelId         *string `json:"ModelId" name:"ModelId"`
		ModelName       *string `json:"ModelName" name:"ModelName"`
		Description     *string `json:"Description" name:"Description"`
		Icon            *string `json:"Icon" name:"Icon"`
		FreeQuotaStatus *string `json:"FreeQuotaStatus" name:"FreeQuotaStatus"`
		ActiveStatus    *int    `json:"ActiveStatus" name:"ActiveStatus"`
		FreeTotalQuota  *int64  `json:"FreeTotalQuota" name:"FreeTotalQuota"`
		FreeUsedQuota   *int64  `json:"FreeUsedQuota" name:"FreeUsedQuota"`
		BatchSupported  *bool   `json:"BatchSupported" name:"BatchSupported"`
		VideoModel      *bool   `json:"VideoModel" name:"VideoModel"`
		Tpm             *int    `json:"Tpm" name:"Tpm"`
		Rpm             *int    `json:"Rpm" name:"Rpm"`
	} `json:"Data"`
}

func (r *DescribeModelQuotasResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeModelQuotasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableModelsRequest struct {
	*ksyunhttp.BaseRequest
	ModelIds []*string `json:"ModelIds,omitempty" name:"ModelIds"`
}

func (r *DisableModelsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DisableModelsResponse struct {
	*ksyunhttp.BaseResponse
	Success   *bool   `json:"Success" name:"Success"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DisableModelsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableModelsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableOverFreeLimitRequest struct {
	*ksyunhttp.BaseRequest
	ModelIds []*string `json:"ModelIds,omitempty" name:"ModelIds"`
}

func (r *EnableOverFreeLimitRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableOverFreeLimitResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Success   *bool   `json:"Success" name:"Success"`
}

func (r *EnableOverFreeLimitResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableOverFreeLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTrainJobEventsRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	TrainJobId     *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
}

func (r *DescribeTrainJobEventsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTrainJobEventsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	DataSet   []struct {
		FirstSeen *string `json:"FirstSeen" name:"FirstSeen"`
		LastSeen  *string `json:"LastSeen" name:"LastSeen"`
		Type      *string `json:"Type" name:"Type"`
		Object    struct {
			Kind      *string `json:"Kind" name:"Kind"`
			Namespace *string `json:"Namespace" name:"Namespace"`
			Name      *string `json:"Name" name:"Name"`
		} `json:"Object" name:"Object"`
		Reason  *string `json:"Reason" name:"Reason"`
		Message *string `json:"Message" name:"Message"`
		Source  struct {
			Component *string `json:"component" name:"component"`
		} `json:"Source" name:"Source"`
		Count *int `json:"Count" name:"Count"`
	} `json:"DataSet"`
}

func (r *DescribeTrainJobEventsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTrainJobEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopTrainJobRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
}

func (r *StopTrainJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopTrainJobResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
}

func (r *StopTrainJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopTrainJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartTrainJobRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
}

func (r *StartTrainJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StartTrainJobResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
}

func (r *StartTrainJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartTrainJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteTrainJobRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
}

func (r *DeleteTrainJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteTrainJobResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
}

func (r *DeleteTrainJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteTrainJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyTrainJobRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId         *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
	Priority           *string `json:"Priority,omitempty" name:"Priority"`
	HoldingTimeMinutes *int    `json:"HoldingTimeMinutes,omitempty" name:"HoldingTimeMinutes"`
}

func (r *ModifyTrainJobRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyTrainJobResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
}

func (r *ModifyTrainJobResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyTrainJobResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTrainJobPodLogsRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	TrainJobId     *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
	PodName        *string `json:"PodName,omitempty" name:"PodName"`
	SinceSeconds   *int    `json:"SinceSeconds,omitempty" name:"SinceSeconds"`
	TailLines      *int    `json:"TailLines,omitempty" name:"TailLines"`
}

func (r *DescribeTrainJobPodLogsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTrainJobPodLogsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	PodLogs   *string `json:"PodLogs" name:"PodLogs"`
}

func (r *DescribeTrainJobPodLogsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTrainJobPodLogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTrainJobPodsRequest struct {
	*ksyunhttp.BaseRequest
	Marker     *string                       `json:"Marker,omitempty" name:"Marker"`
	MaxResults *string                       `json:"MaxResults,omitempty" name:"MaxResults"`
	TrainJobId *string                       `json:"TrainJobId,omitempty" name:"TrainJobId"`
	Filter     []*DescribeTrainJobPodsFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *DescribeTrainJobPodsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTrainJobPodsResponse struct {
	*ksyunhttp.BaseResponse
	MaxResults     *int `json:"MaxResults" name:"MaxResults"`
	TrainJobPodSet []struct {
		TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
		Role       *string `json:"Role" name:"Role"`
		StartTimes *int    `json:"StartTimes" name:"StartTimes"`
		PodName    *string `json:"PodName" name:"PodName"`
		Status     struct {
			State                  *string `json:"State" name:"State"`
			ContainerState         *string `json:"ContainerState" name:"ContainerState"`
			SubmitTime             *string `json:"SubmitTime" name:"SubmitTime"`
			StartTime              *string `json:"StartTime" name:"StartTime"`
			EndTime                *string `json:"EndTime" name:"EndTime"`
			Ip                     *string `json:"Ip" name:"Ip"`
			RestartCount           *int    `json:"RestartCount" name:"RestartCount"`
			DeviceHealthCheckState *string `json:"DeviceHealthCheckState" name:"DeviceHealthCheckState"`
			PodIp                  *string `json:"PodIp" name:"PodIp"`
		} `json:"Status" name:"Status"`
		ContainerName *string `json:"ContainerName" name:"ContainerName"`
		Kind          *string `json:"Kind" name:"Kind"`
		NameSpace     *string `json:"NameSpace" name:"NameSpace"`
	} `json:"TrainJobPodSet"`
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	Marker     *int    `json:"Marker" name:"Marker"`
}

func (r *DescribeTrainJobPodsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTrainJobPodsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInferencesRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId []*string                   `json:"InferenceId,omitempty" name:"InferenceId"`
	Filter      []*DescribeInferencesFilter `json:"Filter,omitempty" name:"Filter"`
	Scope       *string                     `json:"Scope,omitempty" name:"Scope"`
	PageSize    *int                        `json:"PageSize,omitempty" name:"PageSize"`
	Page        *int                        `json:"Page,omitempty" name:"Page"`
}

func (r *DescribeInferencesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeInferencesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId    *string `json:"RequestId" name:"RequestId"`
	PageSize     *int    `json:"PageSize" name:"PageSize"`
	Page         *int    `json:"Page" name:"Page"`
	TotalCount   *int    `json:"TotalCount" name:"TotalCount"`
	InferenceSet []struct {
		InferenceName  *string `json:"InferenceName" name:"InferenceName"`
		InferenceId    *string `json:"InferenceId" name:"InferenceId"`
		Status         *string `json:"Status" name:"Status"`
		IngressEnabled *bool   `json:"IngressEnabled" name:"IngressEnabled"`
		Description    *string `json:"Description" name:"Description"`
		CreateTime     *string `json:"CreateTime" name:"CreateTime"`
		Duration       *string `json:"Duration" name:"Duration"`
		UpdateTime     *string `json:"UpdateTime" name:"UpdateTime"`
		ModelName      *string `json:"ModelName" name:"ModelName"`
		BaseImage      *string `json:"BaseImage" name:"BaseImage"`
		CustomImage    *string `json:"CustomImage" name:"CustomImage"`
		EntryPoint     *string `json:"EntryPoint" name:"EntryPoint"`
		AccessAddress  *string `json:"AccessAddress" name:"AccessAddress"`
		Port           *int    `json:"Port" name:"Port"`
		Env            []struct {
			Name  *string `json:"Name" name:"Name"`
			Value *string `json:"Value" name:"Value"`
		} `json:"Env" name:"Env"`
		CmdOptions []struct {
			Name  *string `json:"Name" name:"Name"`
			Value *string `json:"Value" name:"Value"`
		} `json:"CmdOptions" name:"CmdOptions"`
		ResourcePoolId  *string `json:"ResourcePoolId" name:"ResourcePoolId"`
		DeploymentType  *string `json:"DeploymentType" name:"DeploymentType"`
		Engine          *string `json:"Engine" name:"Engine"`
		AccessType      *string `json:"AccessType" name:"AccessType"`
		ClusterId       *string `json:"ClusterId" name:"ClusterId"`
		QueueName       *string `json:"QueueName" name:"QueueName"`
		GPUType         *string `json:"GPUType" name:"GPUType"`
		GPUNum          *string `json:"GPUNum" name:"GPUNum"`
		CPUNum          *int    `json:"CPUNum" name:"CPUNum"`
		Memory          *int    `json:"Memory" name:"Memory"`
		Distributed     *bool   `json:"Distributed" name:"Distributed"`
		NodeNum         *int    `json:"NodeNum" name:"NodeNum"`
		Replicas        *int    `json:"Replicas" name:"Replicas"`
		CurrentReplicas *int    `json:"CurrentReplicas" name:"CurrentReplicas"`
		VpcId           *string `json:"VpcId" name:"VpcId"`
		SubnetId        *string `json:"SubnetId" name:"SubnetId"`
		StorageConfigs  []struct {
			StorageConfigId   *string `json:"StorageConfigId" name:"StorageConfigId"`
			StorageConfigType *string `json:"StorageConfigType" name:"StorageConfigType"`
			MountPath         *string `json:"MountPath" name:"MountPath"`
			MountProtocol     *string `json:"MountProtocol" name:"MountProtocol"`
		} `json:"StorageConfigs" name:"StorageConfigs"`
		AutoScaleEnable      *bool   `json:"AutoScaleEnable" name:"AutoScaleEnable"`
		ModelStorageEnabled  *bool   `json:"ModelStorageEnabled" name:"ModelStorageEnabled"`
		ModelStoragePath     *string `json:"ModelStoragePath" name:"ModelStoragePath"`
		ImageUrl             *string `json:"ImageUrl" name:"ImageUrl"`
		ImageId              *string `json:"ImageId" name:"ImageId"`
		ImageSource          *string `json:"ImageSource" name:"ImageSource"`
		ImageRegistryId      *string `json:"ImageRegistryId" name:"ImageRegistryId"`
		ImageRepoId          *string `json:"ImageRepoId" name:"ImageRepoId"`
		ImageTagId           *string `json:"ImageTagId" name:"ImageTagId"`
		ImageRegistryName    *string `json:"ImageRegistryName" name:"ImageRegistryName"`
		ImageRepoName        *string `json:"ImageRepoName" name:"ImageRepoName"`
		ImageTagName         *string `json:"ImageTagName" name:"ImageTagName"`
		RunOnCPU             *bool   `json:"RunOnCPU" name:"RunOnCPU"`
		HostNetworkEnabled   *bool   `json:"HostNetworkEnabled" name:"HostNetworkEnabled"`
		ConsistentHashEnable *bool   `json:"ConsistentHashEnable" name:"ConsistentHashEnable"`
		ConsistentHashHeader *string `json:"ConsistentHashHeader" name:"ConsistentHashHeader"`
		Deleted              *bool   `json:"Deleted" name:"Deleted"`
		DeleteTime           *string `json:"DeleteTime" name:"DeleteTime"`
	} `json:"InferenceSet"`
}

func (r *DescribeInferencesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInferencesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetInferenceAutoScaleStrategyRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId       *string                                         `json:"InferenceId,omitempty" name:"InferenceId"`
	AutoScaleEnable   *bool                                           `json:"AutoScaleEnable,omitempty" name:"AutoScaleEnable"`
	AutoScaleStrategy *SetInferenceAutoScaleStrategyAutoScaleStrategy `json:"AutoScaleStrategy,omitempty" name:"AutoScaleStrategy"`
}

func (r *SetInferenceAutoScaleStrategyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type SetInferenceAutoScaleStrategyResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *SetInferenceAutoScaleStrategyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetInferenceAutoScaleStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteInferenceRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
}

func (r *DeleteInferenceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteInferenceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *DeleteInferenceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteInferenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopInferenceRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
}

func (r *StopInferenceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopInferenceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *StopInferenceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopInferenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetInferenceDetailRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
}

func (r *GetInferenceDetailRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetInferenceDetailResponse struct {
	*ksyunhttp.BaseResponse
	RequestId       *string `json:"RequestId" name:"RequestId"`
	InferenceDetail struct {
		InferenceName  *string `json:"InferenceName" name:"InferenceName"`
		InferenceId    *string `json:"InferenceId" name:"InferenceId"`
		Status         *string `json:"Status" name:"Status"`
		IngressEnabled *bool   `json:"IngressEnabled" name:"IngressEnabled"`
		Description    *string `json:"Description" name:"Description"`
		CreateTime     *string `json:"CreateTime" name:"CreateTime"`
		Duration       *string `json:"Duration" name:"Duration"`
		UpdateTime     *string `json:"UpdateTime" name:"UpdateTime"`
		ModelName      *string `json:"ModelName" name:"ModelName"`
		BaseImage      *string `json:"BaseImage" name:"BaseImage"`
		CustomImage    *string `json:"CustomImage" name:"CustomImage"`
		EntryPoint     *string `json:"EntryPoint" name:"EntryPoint"`
		AccessAddress  *string `json:"AccessAddress" name:"AccessAddress"`
		Port           *int    `json:"Port" name:"Port"`
		Env            []struct {
			Name  *string `json:"Name" name:"Name"`
			Value *string `json:"Value" name:"Value"`
		} `json:"Env" name:"Env"`
		CmdOptions []struct {
			Name  *string `json:"Name" name:"Name"`
			Value *string `json:"Value" name:"Value"`
		} `json:"CmdOptions" name:"CmdOptions"`
		ResourcePoolId  *string `json:"ResourcePoolId" name:"ResourcePoolId"`
		DeploymentType  *string `json:"DeploymentType" name:"DeploymentType"`
		Engine          *string `json:"Engine" name:"Engine"`
		AccessType      *string `json:"AccessType" name:"AccessType"`
		ClusterId       *string `json:"ClusterId" name:"ClusterId"`
		QueueName       *string `json:"QueueName" name:"QueueName"`
		GPUType         *string `json:"GPUType" name:"GPUType"`
		GPUNum          *string `json:"GPUNum" name:"GPUNum"`
		CPUNum          *int    `json:"CPUNum" name:"CPUNum"`
		Memory          *int    `json:"Memory" name:"Memory"`
		Distributed     *bool   `json:"Distributed" name:"Distributed"`
		NodeNum         *int    `json:"NodeNum" name:"NodeNum"`
		Replicas        *int    `json:"Replicas" name:"Replicas"`
		CurrentReplicas *int    `json:"CurrentReplicas" name:"CurrentReplicas"`
		VpcId           *string `json:"VpcId" name:"VpcId"`
		SubnetId        *string `json:"SubnetId" name:"SubnetId"`
		StorageConfigs  []struct {
			StorageConfigId   *string `json:"StorageConfigId" name:"StorageConfigId"`
			StorageConfigName *string `json:"StorageConfigName" name:"StorageConfigName"`
			StorageConfigType *string `json:"StorageConfigType" name:"StorageConfigType"`
			StorageType       *string `json:"StorageType" name:"StorageType"`
			MountPath         *string `json:"MountPath" name:"MountPath"`
			MountProtocol     *string `json:"MountProtocol" name:"MountProtocol"`
		} `json:"StorageConfigs" name:"StorageConfigs"`
		AutoScaleEnable      *bool   `json:"AutoScaleEnable" name:"AutoScaleEnable"`
		ModelStorageEnabled  *bool   `json:"ModelStorageEnabled" name:"ModelStorageEnabled"`
		ModelStoragePath     *string `json:"ModelStoragePath" name:"ModelStoragePath"`
		ImageUrl             *string `json:"ImageUrl" name:"ImageUrl"`
		ImageId              *string `json:"ImageId" name:"ImageId"`
		ImageSource          *string `json:"ImageSource" name:"ImageSource"`
		ImageRegistryId      *string `json:"ImageRegistryId" name:"ImageRegistryId"`
		ImageRepoId          *string `json:"ImageRepoId" name:"ImageRepoId"`
		ImageTagId           *string `json:"ImageTagId" name:"ImageTagId"`
		ImageRegistryName    *string `json:"ImageRegistryName" name:"ImageRegistryName"`
		ImageRepoName        *string `json:"ImageRepoName" name:"ImageRepoName"`
		ImageTagName         *string `json:"ImageTagName" name:"ImageTagName"`
		RunOnCPU             *bool   `json:"RunOnCPU" name:"RunOnCPU"`
		HostNetworkEnabled   *bool   `json:"HostNetworkEnabled" name:"HostNetworkEnabled"`
		ConsistentHashEnable *bool   `json:"ConsistentHashEnable" name:"ConsistentHashEnable"`
		ConsistentHashHeader *string `json:"ConsistentHashHeader" name:"ConsistentHashHeader"`
	} `json:"InferenceDetail"`
}

func (r *GetInferenceDetailResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetInferenceDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartInferenceRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
}

func (r *StartInferenceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StartInferenceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *StartInferenceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartInferenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyInferenceRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId        *string                      `json:"InferenceId,omitempty" name:"InferenceId"`
	InferenceName      *string                      `json:"InferenceName,omitempty" name:"InferenceName"`
	Description        *string                      `json:"Description,omitempty" name:"Description"`
	EntryPoint         *string                      `json:"EntryPoint,omitempty" name:"EntryPoint"`
	ImageSource        *string                      `json:"ImageSource,omitempty" name:"ImageSource"`
	ImageId            *string                      `json:"ImageId,omitempty" name:"ImageId"`
	ImageRegistryId    *string                      `json:"ImageRegistryId,omitempty" name:"ImageRegistryId"`
	ImageRepoId        *string                      `json:"ImageRepoId,omitempty" name:"ImageRepoId"`
	ImageTagId         *string                      `json:"ImageTagId,omitempty" name:"ImageTagId"`
	Env                []*ModifyInferenceEnv        `json:"Env,omitempty" name:"Env"`
	CmdOptions         []*ModifyInferenceCmdOptions `json:"CmdOptions,omitempty" name:"CmdOptions"`
	HostNetworkEnabled *bool                        `json:"HostNetworkEnabled,omitempty" name:"HostNetworkEnabled"`
}

func (r *ModifyInferenceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyInferenceResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *ModifyInferenceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyInferenceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetInferenceReplicasRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string `json:"InferenceId,omitempty" name:"InferenceId"`
	Replicas    *int    `json:"Replicas,omitempty" name:"Replicas"`
}

func (r *SetInferenceReplicasRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type SetInferenceReplicasResponse struct {
	*ksyunhttp.BaseResponse
	RequestId   *string `json:"RequestId" name:"RequestId"`
	InferenceId *string `json:"InferenceId" name:"InferenceId"`
}

func (r *SetInferenceReplicasResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetInferenceReplicasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourcePoolsRequest struct {
	*ksyunhttp.BaseRequest
	Sort             *string                        `json:"Sort,omitempty" name:"Sort"`
	Page             *int                           `json:"Page,omitempty" name:"Page"`
	PageSize         *int                           `json:"PageSize,omitempty" name:"PageSize"`
	ResourcePoolName *string                        `json:"ResourcePoolName,omitempty" name:"ResourcePoolName"`
	Component        *string                        `json:"Component,omitempty" name:"Component"`
	ResourcePoolId   []*string                      `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	Filter           []*DescribeResourcePoolsFilter `json:"Filter,omitempty" name:"Filter"`
	EnableVolume     *bool                          `json:"EnableVolume,omitempty" name:"EnableVolume"`
}

func (r *DescribeResourcePoolsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeResourcePoolsResponse struct {
	*ksyunhttp.BaseResponse
	ResourcePoolSet []struct {
		ResourcePoolId        *string   `json:"ResourcePoolId" name:"ResourcePoolId"`
		ResourcePoolName      *string   `json:"ResourcePoolName" name:"ResourcePoolName"`
		Description           *string   `json:"Description" name:"Description"`
		ResourcePoolType      *string   `json:"ResourcePoolType" name:"ResourcePoolType"`
		VpcId                 *string   `json:"VpcId" name:"VpcId"`
		Status                *string   `json:"Status" name:"Status"`
		CreateTime            *string   `json:"CreateTime" name:"CreateTime"`
		GpuNodeNum            *int      `json:"GpuNodeNum" name:"GpuNodeNum"`
		AvailableGpuNodeNum   *int      `json:"AvailableGpuNodeNum" name:"AvailableGpuNodeNum"`
		GpuNum                *int      `json:"GpuNum" name:"GpuNum"`
		AvailableGpuNum       *int      `json:"AvailableGpuNum" name:"AvailableGpuNum"`
		PrometheusId          *string   `json:"PrometheusId" name:"PrometheusId"`
		ClusterId             *string   `json:"ClusterId" name:"ClusterId"`
		Purpose               *string   `json:"Purpose" name:"Purpose"`
		Components            []*string `json:"Components" name:"Components"`
		LogProjectName        *string   `json:"LogProjectName" name:"LogProjectName"`
		LogPoolName           *string   `json:"LogPoolName" name:"LogPoolName"`
		FileSystemId          *string   `json:"FileSystemId" name:"FileSystemId"`
		EnableKPFSPerformance *bool     `json:"EnableKPFSPerformance" name:"EnableKPFSPerformance"`
		EnableKlog            *bool     `json:"EnableKlog" name:"EnableKlog"`
		EnableVolume          *bool     `json:"EnableVolume" name:"EnableVolume"`
		VolumeChargeType      *string   `json:"VolumeChargeType" name:"VolumeChargeType"`
		VolumeQuota           *int      `json:"VolumeQuota" name:"VolumeQuota"`
		VolumeAllocated       *int      `json:"VolumeAllocated" name:"VolumeAllocated"`
		KceVersion            *string   `json:"KceVersion" name:"KceVersion"`
	} `json:"ResourcePoolSet"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	PageSize   *int    `json:"PageSize" name:"PageSize"`
	Page       *int    `json:"Page" name:"Page"`
	RequestId  *string `json:"RequestId" name:"RequestId"`
}

func (r *DescribeResourcePoolsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeResourcePoolsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourcePoolInstancesRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string                                `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	PageSize       *int                                   `json:"PageSize,omitempty" name:"PageSize"`
	Page           *int                                   `json:"Page,omitempty" name:"Page"`
	InstanceName   *string                                `json:"InstanceName,omitempty" name:"InstanceName"`
	InstanceId     []*string                              `json:"InstanceId,omitempty" name:"InstanceId"`
	ProjectId      []*string                              `json:"ProjectId,omitempty" name:"ProjectId"`
	Filter         []*DescribeResourcePoolInstancesFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *DescribeResourcePoolInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeResourcePoolInstancesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId               *string `json:"RequestId" name:"RequestId"`
	PageSize                *int    `json:"PageSize" name:"PageSize"`
	Page                    *int    `json:"Page" name:"Page"`
	TotalCount              *int    `json:"TotalCount" name:"TotalCount"`
	ResourcePoolInstanceSet []struct {
		ResourcePoolId      *string `json:"ResourcePoolId" name:"ResourcePoolId"`
		InstanceId          *string `json:"InstanceId" name:"InstanceId"`
		InstanceName        *string `json:"InstanceName" name:"InstanceName"`
		K8sRole             *string `json:"K8sRole" name:"K8sRole"`
		InstanceStatus      *string `json:"InstanceStatus" name:"InstanceStatus"`
		InstanceType        *string `json:"InstanceType" name:"InstanceType"`
		NodeType            *string `json:"NodeType" name:"NodeType"`
		InstanceIp          *string `json:"InstanceIp" name:"InstanceIp"`
		VpcId               *string `json:"VpcId" name:"VpcId"`
		AvailabilityZone    *string `json:"AvailabilityZone" name:"AvailabilityZone"`
		ChargeType          *string `json:"ChargeType" name:"ChargeType"`
		ProjectId           *string `json:"ProjectId" name:"ProjectId"`
		NodeIcon            *string `json:"NodeIcon" name:"NodeIcon"`
		ServiceEndTime      *string `json:"ServiceEndTime" name:"ServiceEndTime"`
		CreateTime          *string `json:"CreateTime" name:"CreateTime"`
		IsTrial             *bool   `json:"IsTrial" name:"IsTrial"`
		IsGpu               *bool   `json:"IsGpu" name:"IsGpu"`
		ResourcePoolType    *string `json:"ResourcePoolType" name:"ResourcePoolType"`
		GpuType             *string `json:"GpuType" name:"GpuType"`
		NetworkInterfaceSet []struct {
			VpcId                *string `json:"VpcId" name:"VpcId"`
			SubnetId             *string `json:"SubnetId" name:"SubnetId"`
			PrivateIpAddress     *string `json:"PrivateIpAddress" name:"PrivateIpAddress"`
			NetworkInterfaceId   *string `json:"NetworkInterfaceId" name:"NetworkInterfaceId"`
			NetworkInterfaceType *string `json:"NetworkInterfaceType" name:"NetworkInterfaceType"`
		} `json:"NetworkInterfaceSet" name:"NetworkInterfaceSet"`
		Cpu struct {
			Allocated   *string `json:"Allocated" name:"Allocated"`
			Allocatable *string `json:"Allocatable" name:"Allocatable"`
		} `json:"Cpu" name:"Cpu"`
		Gpu struct {
			Allocated   *string `json:"Allocated" name:"Allocated"`
			Allocatable *string `json:"Allocatable" name:"Allocatable"`
		} `json:"Gpu" name:"Gpu"`
		Memory struct {
			Allocated   *string `json:"Allocated" name:"Allocated"`
			Allocatable *string `json:"Allocatable" name:"Allocatable"`
		} `json:"Memory" name:"Memory"`
		UnSchedulable          *bool `json:"UnSchedulable" name:"UnSchedulable"`
		SupportPerformanceKPFS *bool `json:"SupportPerformanceKPFS" name:"SupportPerformanceKPFS"`
	} `json:"ResourcePoolInstanceSet"`
}

func (r *DescribeResourcePoolInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeResourcePoolInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableKpfsComponentRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	FileSystemId   *string `json:"FileSystemId,omitempty" name:"FileSystemId"`
}

func (r *EnableKpfsComponentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableKpfsComponentResponse struct {
	*ksyunhttp.BaseResponse
	RequestId      *string `json:"RequestId" name:"RequestId"`
	ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
}

func (r *EnableKpfsComponentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableKpfsComponentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateInferenceEndpointRequest struct {
	*ksyunhttp.BaseRequest
	EndpointName *string                            `json:"EndpointName,omitempty" name:"EndpointName"`
	ProjectId    *string                            `json:"ProjectId,omitempty" name:"ProjectId"`
	ModelName    *string                            `json:"ModelName,omitempty" name:"ModelName"`
	RateLimit    *CreateInferenceEndpointRateLimit  `json:"RateLimit ,omitempty" name:"RateLimit "`
	ModelId      *string                            `json:"ModelId,omitempty" name:"ModelId"`
	QuotaLimit   *CreateInferenceEndpointQuotaLimit `json:"QuotaLimit,omitempty" name:"QuotaLimit"`
}

func (r *CreateInferenceEndpointRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateInferenceEndpointResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *CreateInferenceEndpointResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateInferenceEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInferenceEndpointsRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId   []*string                           `json:"EndpointId,omitempty" name:"EndpointId"`
	EndpointName *string                             `json:"EndpointName,omitempty" name:"EndpointName"`
	Marker       *int                                `json:"Marker,omitempty" name:"Marker"`
	MaxResults   *int                                `json:"MaxResults,omitempty" name:"MaxResults"`
	ProjectId    []*string                           `json:"ProjectId,omitempty" name:"ProjectId"`
	Filter       []*DescribeInferenceEndpointsFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *DescribeInferenceEndpointsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeInferenceEndpointsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	Endpoints  []struct {
		ModelName        *string `json:"ModelName" name:"ModelName"`
		ModelType        *string `json:"ModelType" name:"ModelType"`
		ModelSource      *string `json:"ModelSource" name:"ModelSource"`
		Status           *string `json:"Status" name:"Status"`
		RateLimitEnabled *bool   `json:"RateLimitEnabled" name:"RateLimitEnabled"`
		CreateTime       *string `json:"CreateTime" name:"CreateTime"`
		CreateUserId     *string `json:"CreateUserId" name:"CreateUserId"`
		CreateUserName   *string `json:"CreateUserName" name:"CreateUserName"`
		RateLimitConfig  []struct {
			RPM *int `json:"RPM" name:"RPM"`
			TPM *int `json:"TPM" name:"TPM"`
		} `json:"RateLimitConfig" name:"RateLimitConfig"`
		EndpointId       *string `json:"EndpointId" name:"EndpointId"`
		EndpointName     *string `json:"EndpointName" name:"EndpointName"`
		Description      *string `json:"Description" name:"Description"`
		ProjectId        *string `json:"ProjectId" name:"ProjectId"`
		ProjectName      *string `json:"ProjectName" name:"ProjectName"`
		QuotaLimitConfig struct {
			QuotaLimitCycle  *string `json:"QuotaLimitCycle" name:"QuotaLimitCycle"`
			CustomCycle      *string `json:"CustomCycle" name:"CustomCycle"`
			QuotaLimitAmount *string `json:"QuotaLimitAmount" name:"QuotaLimitAmount"`
			UsedAmount       *string `json:"UsedAmount" name:"UsedAmount"`
			RemainingAmount  *string `json:"RemainingAmount" name:"RemainingAmount"`
			EffectiveTime    *string `json:"EffectiveTime" name:"EffectiveTime"`
			ExpireTime       *string `json:"ExpireTime" name:"ExpireTime"`
		} `json:"QuotaLimitConfig" name:"QuotaLimitConfig"`
		ModelTypeDesc *string `json:"ModelTypeDesc" name:"ModelTypeDesc"`
	} `json:"Endpoints"`
	Marker     *int `json:"Marker" name:"Marker"`
	MaxResults *int `json:"MaxResults" name:"MaxResults"`
}

func (r *DescribeInferenceEndpointsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInferenceEndpointsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableEndpointRateLimitRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId *string                           `json:"EndpointId,omitempty" name:"EndpointId"`
	RateLimit  *EnableEndpointRateLimitRateLimit `json:"RateLimit,omitempty" name:"RateLimit"`
}

func (r *EnableEndpointRateLimitRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableEndpointRateLimitResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *EnableEndpointRateLimitResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableEndpointRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StartInferenceEndpointRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId *string `json:"EndpointId,omitempty" name:"EndpointId"`
}

func (r *StartInferenceEndpointRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StartInferenceEndpointResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *StartInferenceEndpointResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StartInferenceEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StopInferenceEndpointRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId *string `json:"EndpointId,omitempty" name:"EndpointId"`
}

func (r *StopInferenceEndpointRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type StopInferenceEndpointResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *StopInferenceEndpointResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *StopInferenceEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteInferenceEndpointRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId *string `json:"EndpointId,omitempty" name:"EndpointId"`
}

func (r *DeleteInferenceEndpointRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteInferenceEndpointResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *DeleteInferenceEndpointResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteInferenceEndpointResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableEndpointRateLimitRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId *string `json:"EndpointId,omitempty" name:"EndpointId"`
}

func (r *DisableEndpointRateLimitRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DisableEndpointRateLimitResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *DisableEndpointRateLimitResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableEndpointRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourcePoolInstanceTasksRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId  *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	InstanceId      *string `json:"InstanceId,omitempty" name:"InstanceId"`
	TaskType        *string `json:"TaskType,omitempty" name:"TaskType"`
	PageSize        *int    `json:"PageSize,omitempty" name:"PageSize"`
	Page            *int    `json:"Page,omitempty" name:"Page"`
	UseIdleResource *bool   `json:"UseIdleResource,omitempty" name:"UseIdleResource"`
}

func (r *DescribeResourcePoolInstanceTasksRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeResourcePoolInstanceTasksResponse struct {
	*ksyunhttp.BaseResponse
	RequestId       *string `json:"RequestId" name:"RequestId"`
	PageSize        *int    `json:"PageSize" name:"PageSize"`
	Page            *int    `json:"Page" name:"Page"`
	TotalCount      *int    `json:"TotalCount" name:"TotalCount"`
	InstanceTaskSet []struct {
		PodInstanceId   *string `json:"PodInstanceId" name:"PodInstanceId"`
		TaskName        *string `json:"TaskName" name:"TaskName"`
		TaskId          *string `json:"TaskId" name:"TaskId"`
		TaskType        *string `json:"TaskType" name:"TaskType"`
		GPUNum          *int    `json:"GPUNum" name:"GPUNum"`
		CPUNum          *int    `json:"CPUNum" name:"CPUNum"`
		MemeryNum       *int    `json:"MemeryNum" name:"MemeryNum"`
		CreateUser      *string `json:"CreateUser" name:"CreateUser"`
		CreateTime      *string `json:"CreateTime" name:"CreateTime"`
		StartTime       *string `json:"StartTime" name:"StartTime"`
		EndTime         *string `json:"EndTime" name:"EndTime"`
		Status          *string `json:"Status" name:"Status"`
		UseIdleResource *bool   `json:"UseIdleResource" name:"UseIdleResource"`
	} `json:"InstanceTaskSet"`
}

func (r *DescribeResourcePoolInstanceTasksResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeResourcePoolInstanceTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetKcrPersonalTokenRequest struct {
	*ksyunhttp.BaseRequest
	UserName *string `json:"UserName,omitempty" name:"UserName"`
	Password *string `json:"Password,omitempty" name:"Password"`
}

func (r *SetKcrPersonalTokenRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type SetKcrPersonalTokenResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Return    *bool   `json:"Return" name:"Return"`
}

func (r *SetKcrPersonalTokenResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetKcrPersonalTokenResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeQueuesRequest struct {
	*ksyunhttp.BaseRequest
	QueueId  []*string               `json:"QueueId,omitempty" name:"QueueId"`
	Page     *int                    `json:"Page,omitempty" name:"Page"`
	PageSize *int                    `json:"PageSize,omitempty" name:"PageSize"`
	Filter   []*DescribeQueuesFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *DescribeQueuesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeQueuesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	PageSize   *int    `json:"PageSize" name:"PageSize"`
	Page       *int    `json:"Page" name:"Page"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	QueueSet   []struct {
		QueueId        *string `json:"QueueId" name:"QueueId"`
		ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
		QueueName      *string `json:"QueueName" name:"QueueName"`
		Description    *string `json:"Description" name:"Description"`
		Reclaimable    *bool   `json:"Reclaimable" name:"Reclaimable"`
		AllowBorrowing *bool   `json:"AllowBorrowing" name:"AllowBorrowing"`
		Status         struct {
			State   *string `json:"State" name:"State"`
			Running *int    `json:"Running" name:"Running"`
			Inqueue *int    `json:"Inqueue" name:"Inqueue"`
			Pending *int    `json:"Pending" name:"Pending"`
			Queuing *int    `json:"Queuing" name:"Queuing"`
		} `json:"Status" name:"Status"`
		CreatorId  *string `json:"CreatorId" name:"CreatorId"`
		CreateTime *string `json:"CreateTime" name:"CreateTime"`
		UpdateTime *string `json:"UpdateTime" name:"UpdateTime"`
		AccessList []struct {
			UserId     *string `json:"UserId" name:"UserId"`
			Permission *string `json:"Permission" name:"Permission"`
		} `json:"AccessList" name:"AccessList"`
		SharedGroupList []struct {
			AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
			Permission    *string `json:"Permission" name:"Permission"`
		} `json:"SharedGroupList" name:"SharedGroupList"`
		Capability struct {
			CPUNum    *int `json:"CPUNum" name:"CPUNum"`
			MemoryNum *int `json:"MemoryNum" name:"MemoryNum"`
			GPUInfos  []struct {
				GPUType *string `json:"GPUType" name:"GPUType"`
				GPUNum  *int    `json:"GPUNum" name:"GPUNum"`
			} `json:"GPUInfos"`
			VolumeNum *int `json:"VolumeNum" name:"VolumeNum"`
		} `json:"Capability" name:"Capability"`
		Allocated struct {
			CPUNum    *int    `json:"CPUNum" name:"CPUNum"`
			MemoryNum *int    `json:"MemoryNum" name:"MemoryNum"`
			GPUNum    *string `json:"GPUNum" name:"GPUNum"`
			VolumeNum *int    `json:"VolumeNum" name:"VolumeNum"`
		} `json:"Allocated" name:"Allocated"`
		QueueType      *string `json:"QueueType" name:"QueueType"`
		NodeSelectType *string `json:"NodeSelectType" name:"NodeSelectType"`
		NodeCount      *int    `json:"NodeCount" name:"NodeCount"`
		NodeSpecs      []struct {
			GPUType      *string   `json:"GPUType" name:"GPUType"`
			HostType     *string   `json:"HostType" name:"HostType"`
			NodeNum      *int      `json:"NodeNum" name:"NodeNum"`
			SpecifyNodes []*string `json:"SpecifyNodes" name:"SpecifyNodes"`
		} `json:"NodeSpecs" name:"NodeSpecs"`
	} `json:"QueueSet"`
	ResourceReservation struct {
		Enabled                     *bool `json:"Enabled" name:"Enabled"`
		LargeTaskGPUThreshold       *int  `json:"LargeTaskGPUThreshold" name:"LargeTaskGPUThreshold"`
		AutoEnableAfterQueueMinutes *int  `json:"AutoEnableAfterQueueMinutes" name:"AutoEnableAfterQueueMinutes"`
		ReserveTimeoutMinutes       *int  `json:"ReserveTimeoutMinutes" name:"ReserveTimeoutMinutes"`
	} `json:"ResourceReservation"`
}

func (r *DescribeQueuesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeQueuesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateQueueRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId      *string                         `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	QueueName           *string                         `json:"QueueName,omitempty" name:"QueueName"`
	QueueType           *string                         `json:"QueueType,omitempty" name:"QueueType"`
	NodeSelectType      *string                         `json:"NodeSelectType,omitempty" name:"NodeSelectType"`
	Capability          *CreateQueueCapability          `json:"Capability,omitempty" name:"Capability"`
	NodeSpec            []*CreateQueueNodeSpec          `json:"NodeSpec,omitempty" name:"NodeSpec"`
	AllowBorrowing      *bool                           `json:"AllowBorrowing,omitempty" name:"AllowBorrowing"`
	Description         *string                         `json:"Description,omitempty" name:"Description"`
	AccessList          []*CreateQueueAccessList        `json:"AccessList,omitempty" name:"AccessList"`
	SharedGroupList     []*CreateQueueSharedGroupList   `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
	WorkloadType        []*string                       `json:"WorkloadType,omitempty" name:"WorkloadType"`
	ResourceReservation *CreateQueueResourceReservation `json:"ResourceReservation,omitempty" name:"ResourceReservation"`
}

func (r *CreateQueueRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateQueueResponse struct {
	*ksyunhttp.BaseResponse
	QueueId   *string `json:"QueueId" name:"QueueId"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *CreateQueueResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateQueueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyQueueRequest struct {
	*ksyunhttp.BaseRequest
	QueueId             *string                         `json:"QueueId,omitempty" name:"QueueId"`
	Capability          *ModifyQueueCapability          `json:"Capability,omitempty" name:"Capability"`
	AllowBorrowing      *bool                           `json:"AllowBorrowing,omitempty" name:"AllowBorrowing"`
	Description         *string                         `json:"Description,omitempty" name:"Description"`
	AccessList          []*ModifyQueueAccessList        `json:"AccessList,omitempty" name:"AccessList"`
	SharedGroupList     []*ModifyQueueSharedGroupList   `json:"SharedGroupList,omitempty" name:"SharedGroupList"`
	WorkloadType        []*string                       `json:"WorkloadType,omitempty" name:"WorkloadType"`
	NodeSpec            []*ModifyQueueNodeSpec          `json:"NodeSpec,omitempty" name:"NodeSpec"`
	NodeSelectType      *string                         `json:"NodeSelectType,omitempty" name:"NodeSelectType"`
	ResourceReservation *ModifyQueueResourceReservation `json:"ResourceReservation,omitempty" name:"ResourceReservation"`
}

func (r *ModifyQueueRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyQueueResponse struct {
	*ksyunhttp.BaseResponse
	QueueId   *string `json:"QueueId" name:"QueueId"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyQueueResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyQueueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteQueueRequest struct {
	*ksyunhttp.BaseRequest
	QueueId *string `json:"QueueId,omitempty" name:"QueueId"`
}

func (r *DeleteQueueRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteQueueResponse struct {
	*ksyunhttp.BaseResponse
	QueueId   *string `json:"QueueId" name:"QueueId"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteQueueResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteQueueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddQueueAccessUserRequest struct {
	*ksyunhttp.BaseRequest
	QueueId      *string `json:"QueueId,omitempty" name:"QueueId"`
	SubAccountId *string `json:"SubAccountId,omitempty" name:"SubAccountId"`
	Permission   *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *AddQueueAccessUserRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type AddQueueAccessUserResponse struct {
	*ksyunhttp.BaseResponse
	QueueId   *string `json:"QueueId" name:"QueueId"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *AddQueueAccessUserResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddQueueAccessUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveQueueAccessUserRequest struct {
	*ksyunhttp.BaseRequest
	QueueId      *string `json:"QueueId,omitempty" name:"QueueId"`
	SubAccountId *string `json:"SubAccountId,omitempty" name:"SubAccountId"`
}

func (r *RemoveQueueAccessUserRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemoveQueueAccessUserResponse struct {
	*ksyunhttp.BaseResponse
	QueueId   *string `json:"QueueId" name:"QueueId"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *RemoveQueueAccessUserResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveQueueAccessUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAgentProductRequest struct {
	*ksyunhttp.BaseRequest
	Name            *string                            `json:"Name,omitempty" name:"Name"`
	Description     *string                            `json:"Description,omitempty" name:"Description"`
	ClientToken     *string                            `json:"ClientToken,omitempty" name:"ClientToken"`
	Framework       *string                            `json:"Framework,omitempty" name:"Framework"`
	DeploymentType  *string                            `json:"DeploymentType,omitempty" name:"DeploymentType"`
	CodeConfig      *CreateAgentProductCodeConfig      `json:"CodeConfig,omitempty" name:"CodeConfig"`
	ContainerConfig *CreateAgentProductContainerConfig `json:"ContainerConfig,omitempty" name:"ContainerConfig"`
	Resource        *CreateAgentProductResource        `json:"Resource,omitempty" name:"Resource"`
	Scaling         *CreateAgentProductScaling         `json:"Scaling,omitempty" name:"Scaling"`
	Storage         *CreateAgentProductStorage         `json:"Storage,omitempty" name:"Storage"`
	KS3MountConfig  *CreateAgentProductKS3MountConfig  `json:"KS3MountConfig,omitempty" name:"KS3MountConfig"`
	SessionAffinity *CreateAgentProductSessionAffinity `json:"SessionAffinity,omitempty" name:"SessionAffinity"`
	Network         *CreateAgentProductNetwork         `json:"Network,omitempty" name:"Network"`
	Access          *CreateAgentProductAccess          `json:"Access,omitempty" name:"Access"`
	Advanced        *CreateAgentProductAdvanced        `json:"Advanced,omitempty" name:"Advanced"`
	ComponentConfig *CreateAgentProductComponentConfig `json:"ComponentConfig,omitempty" name:"ComponentConfig"`
	UiConfig        *CreateAgentProductUiConfig        `json:"UiConfig,omitempty" name:"UiConfig"`
	DeployMode      *string                            `json:"DeployMode,omitempty" name:"DeployMode"`
	MemoryConfig    *CreateAgentProductMemoryConfig    `json:"MemoryConfig,omitempty" name:"MemoryConfig"`
	AutoPay         *bool                              `json:"AutoPay,omitempty" name:"AutoPay"`
}

func (r *CreateAgentProductRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateAgentProductResponse struct {
	*ksyunhttp.BaseResponse
}

func (r *CreateAgentProductResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateAgentProductResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAgentsRequest struct {
	*ksyunhttp.BaseRequest
	Page      *int    `json:"Page,omitempty" name:"Page"`
	PageSize  *int    `json:"PageSize,omitempty" name:"PageSize"`
	Name      *string `json:"Name,omitempty" name:"Name"`
	Id        *string `json:"Id,omitempty" name:"Id"`
	Status    *string `json:"Status,omitempty" name:"Status"`
	Framework *string `json:"Framework,omitempty" name:"Framework"`
}

func (r *ListAgentsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListAgentsResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Agents []struct {
			AgentId  *string `json:"AgentId" name:"AgentId"`
			Resource struct {
				Cpu    *int `json:"Cpu" name:"Cpu"`
				Memory *int `json:"Memory" name:"Memory"`
			} `json:"Resource"`
			AgentRuntimeId  *string `json:"AgentRuntimeId" name:"AgentRuntimeId"`
			Name            *string `json:"Name" name:"Name"`
			Description     *string `json:"Description" name:"Description"`
			Status          *string `json:"Status" name:"Status"`
			Phase           *string `json:"Phase" name:"Phase"`
			Message         *string `json:"Message" name:"Message"`
			FreezeDeadline  *string `json:"FreezeDeadline" name:"FreezeDeadline"`
			FreezeReason    *string `json:"FreezeReason" name:"FreezeReason"`
			Endpoint        *string `json:"Endpoint" name:"Endpoint"`
			Replicas        *int    `json:"Replicas" name:"Replicas"`
			ReadyReplicas   *int    `json:"ReadyReplicas" name:"ReadyReplicas"`
			DeploymentState struct {
				DesiredVersionId  *string `json:"DesiredVersionId" name:"DesiredVersionId"`
				ObservedVersionId *string `json:"ObservedVersionId" name:"ObservedVersionId"`
				Ready             *bool   `json:"Ready" name:"Ready"`
				Phase             *string `json:"Phase" name:"Phase"`
				Error             struct {
				} `json:"Error" name:"Error"`
				UpdatedAt *string `json:"UpdatedAt" name:"UpdatedAt"`
			} `json:"DeploymentState"`
			Framework    *string `json:"Framework" name:"Framework"`
			ArtifactType *string `json:"ArtifactType" name:"ArtifactType"`
			Region       *string `json:"Region" name:"Region"`
			MemoryConfig struct {
				MemorySystem      *string `json:"MemorySystem" name:"MemorySystem"`
				Mem0InstanceId    *string `json:"Mem0InstanceId" name:"Mem0InstanceId"`
				Mem0InstanceName  *string `json:"Mem0InstanceName" name:"Mem0InstanceName"`
				Mem0Region        *string `json:"Mem0Region" name:"Mem0Region"`
				LanceDbDeployMode *string `json:"LanceDbDeployMode" name:"LanceDbDeployMode"`
				LanceDbKs3Uri     *string `json:"LanceDbKs3Uri" name:"LanceDbKs3Uri"`
			} `json:"MemoryConfig"`
			ComponentConfig struct {
				KnowledgeBase struct {
					Id     *string `json:"Id" name:"Id"`
					Name   *string `json:"Name" name:"Name"`
					ApiKey *string `json:"ApiKey" name:"ApiKey"`
				} `json:"KnowledgeBase" name:"KnowledgeBase"`
				Memory struct {
					Id     *string `json:"Id" name:"Id"`
					Name   *string `json:"Name" name:"Name"`
					ApiKey *string `json:"ApiKey" name:"ApiKey"`
				} `json:"Memory" name:"Memory"`
				Sandbox struct {
					Id     *string `json:"Id" name:"Id"`
					Name   *string `json:"Name" name:"Name"`
					ApiKey *string `json:"ApiKey" name:"ApiKey"`
				} `json:"Sandbox" name:"Sandbox"`
				SkillWorkspace struct {
					Id     *string `json:"Id" name:"Id"`
					Name   *string `json:"Name" name:"Name"`
					ApiKey *string `json:"ApiKey" name:"ApiKey"`
				} `json:"SkillWorkspace" name:"SkillWorkspace"`
				SessionManagement struct {
					SessionResourceId *string `json:"SessionResourceId" name:"SessionResourceId"`
					Password          *string `json:"Password" name:"Password"`
				} `json:"SessionManagement" name:"SessionManagement"`
				A2ASpace struct {
					RuntimeProfile *string `json:"RuntimeProfile" name:"RuntimeProfile"`
				} `json:"A2ASpace" name:"A2ASpace"`
			} `json:"ComponentConfig"`
			IsPrivate *bool   `json:"IsPrivate" name:"IsPrivate"`
			Creator   *string `json:"Creator" name:"Creator"`
			CreatedAt *string `json:"CreatedAt" name:"CreatedAt"`
			UpdatedAt *string `json:"UpdatedAt" name:"UpdatedAt"`
		} `json:"Agents" name:"Agents"`
		Total    *int `json:"Total" name:"Total"`
		Page     *int `json:"Page" name:"Page"`
		PageSize *int `json:"PageSize" name:"PageSize"`
	} `json:"Data"`
}

func (r *ListAgentsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAgentsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetAgentRequest struct {
	*ksyunhttp.BaseRequest
	AgentId *string `json:"AgentId,omitempty" name:"AgentId"`
}

func (r *GetAgentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetAgentResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		QuickAccess struct {
			PublicEndpoint  *string `json:"PublicEndpoint" name:"PublicEndpoint"`
			PrivateEndpoint *string `json:"PrivateEndpoint" name:"PrivateEndpoint"`
			ApiKey          *string `json:"ApiKey" name:"ApiKey"`
		} `json:"QuickAccess" name:"QuickAccess"`
		Basic struct {
			AgentId        *string `json:"AgentId" name:"AgentId"`
			InstanceId     *string `json:"InstanceId" name:"InstanceId"`
			Name           *string `json:"Name" name:"Name"`
			Description    *string `json:"Description" name:"Description"`
			Status         *string `json:"Status" name:"Status"`
			Phase          *string `json:"Phase" name:"Phase"`
			Message        *string `json:"Message" name:"Message"`
			FreezeDeadline *string `json:"FreezeDeadline" name:"FreezeDeadline"`
			FreezeReason   *string `json:"FreezeReason" name:"FreezeReason"`
			Replicas       *int    `json:"Replicas" name:"Replicas"`
			ReadyReplicas  *int    `json:"ReadyReplicas" name:"ReadyReplicas"`
			Creator        *string `json:"Creator" name:"Creator"`
			IsPrivate      *bool   `json:"IsPrivate" name:"IsPrivate"`
			CreatedAt      *string `json:"CreatedAt" name:"CreatedAt"`
			UpdatedAt      *string `json:"UpdatedAt" name:"UpdatedAt"`
		} `json:"Basic" name:"Basic"`
		Deployment struct {
			DeploymentType *string `json:"DeploymentType" name:"DeploymentType"`
			ArtifactPath   *string `json:"ArtifactPath" name:"ArtifactPath"`
			Framework      *string `json:"Framework" name:"Framework"`
			Region         *string `json:"Region" name:"Region"`
			Resource       struct {
				Cpu    *int `json:"Cpu" name:"Cpu"`
				Memory *int `json:"Memory" name:"Memory"`
			} `json:"Resource"`
			Scaling struct {
				MinReplicas    *int `json:"MinReplicas" name:"MinReplicas"`
				MaxReplicas    *int `json:"MaxReplicas" name:"MaxReplicas"`
				QpsPerInstance *int `json:"QpsPerInstance" name:"QpsPerInstance"`
			} `json:"Scaling"`
			Storage struct {
				MountPath *string `json:"MountPath" name:"MountPath"`
				SizeGi    *int    `json:"SizeGi" name:"SizeGi"`
			} `json:"Storage"`
			KS3MountConfig struct {
				BucketName *string `json:"BucketName" name:"BucketName"`
				BucketPath *string `json:"BucketPath" name:"BucketPath"`
				Endpoint   *string `json:"Endpoint" name:"Endpoint"`
				MountDir   *string `json:"MountDir" name:"MountDir"`
				ReadOnly   *bool   `json:"ReadOnly" name:"ReadOnly"`
				AkId       *string `json:"AkId" name:"AkId"`
				AkSecret   *string `json:"AkSecret" name:"AkSecret"`
			} `json:"KS3MountConfig"`
			SessionAffinity struct {
				Enabled *bool   `json:"Enabled" name:"Enabled"`
				Type    *string `json:"Type" name:"Type"`
				MaxAge  *int    `json:"MaxAge" name:"MaxAge"`
			} `json:"SessionAffinity"`
			CodeConfig struct {
				Path                      *string   `json:"Path" name:"Path"`
				AccessKey                 *string   `json:"AccessKey" name:"AccessKey"`
				SecretKey                 *string   `json:"SecretKey" name:"SecretKey"`
				Region                    *string   `json:"Region" name:"Region"`
				Bucket                    *string   `json:"Bucket" name:"Bucket"`
				Language                  *string   `json:"Language" name:"Language"`
				Command                   []*string `json:"Command" name:"Command"`
				Checksum                  *string   `json:"Checksum" name:"Checksum"`
				AgentKernelContractDigest *string   `json:"AgentKernelContractDigest" name:"AgentKernelContractDigest"`
			} `json:"CodeConfig"`
			ContainerConfig struct {
				ImageType            *string   `json:"ImageType" name:"ImageType"`
				EnterpriseInstance   *string   `json:"EnterpriseInstance" name:"EnterpriseInstance"`
				EnterpriseInstanceId *string   `json:"EnterpriseInstanceId" name:"EnterpriseInstanceId"`
				NameSpace            *string   `json:"NameSpace" name:"NameSpace"`
				ImageRepo            *string   `json:"ImageRepo" name:"ImageRepo"`
				ImageVersion         *string   `json:"ImageVersion" name:"ImageVersion"`
				ImageAddr            *string   `json:"ImageAddr" name:"ImageAddr"`
				UserName             *string   `json:"UserName" name:"UserName"`
				Password             *string   `json:"Password" name:"Password"`
				Visibility           *string   `json:"Visibility" name:"Visibility"`
				RequireCredential    *bool     `json:"RequireCredential" name:"RequireCredential"`
				Command              []*string `json:"Command" name:"Command"`
				Port                 *int      `json:"Port" name:"Port"`
			} `json:"ContainerConfig"`
			RuntimeConfig struct {
				Name           *string `json:"Name" name:"Name"`
				Version        *string `json:"Version" name:"Version"`
				ManifestSha256 *string `json:"ManifestSha256" name:"ManifestSha256"`
				ImageDigest    *string `json:"ImageDigest" name:"ImageDigest"`
				Package        *string `json:"Package" name:"Package"`
				Protocol       *string `json:"Protocol" name:"Protocol"`
				ManifestFormat *string `json:"ManifestFormat" name:"ManifestFormat"`
				Startup        struct {
					Command     []*string `json:"Command" name:"Command"`
					Port        *int      `json:"Port" name:"Port"`
					HealthCheck struct {
						Protocol *string `json:"Protocol" name:"Protocol"`
						Path     *string `json:"Path" name:"Path"`
					} `json:"HealthCheck"`
					Sources struct {
					} `json:"Sources"`
					TemplateVersion *string `json:"TemplateVersion" name:"TemplateVersion"`
					Overrides       struct {
					} `json:"Overrides"`
				} `json:"Startup" name:"Startup"`
				PluginArtifacts []struct {
					SchemaVersion   *string   `json:"schema_version" name:"schema_version"`
					ArtifactId      *string   `json:"artifact_id" name:"artifact_id"`
					ArtifactPath    *string   `json:"artifact_path" name:"artifact_path"`
					StorageRegion   *string   `json:"storage_region" name:"storage_region"`
					Receipt         *string   `json:"receipt" name:"receipt"`
					BuildId         *string   `json:"build_id" name:"build_id"`
					ManifestSha256  *string   `json:"manifest_sha256" name:"manifest_sha256"`
					MarketplaceName *string   `json:"marketplace_name" name:"marketplace_name"`
					PluginNames     []*string `json:"PluginNames" name:"PluginNames"`
					SnapshotDigest  *string   `json:"snapshot_digest" name:"snapshot_digest"`
					Bindings        []*string `json:"Bindings" name:"Bindings"`
				} `json:"PluginArtifacts" name:"PluginArtifacts"`
			} `json:"RuntimeConfig"`
			AgentKernelReady *bool   `json:"AgentKernelReady" name:"AgentKernelReady"`
			AgentInstanceId  *string `json:"AgentInstanceId" name:"AgentInstanceId"`
			BundleDigest     *string `json:"BundleDigest" name:"BundleDigest"`
			DeploymentPhase  *string `json:"DeploymentPhase" name:"DeploymentPhase"`
		} `json:"Deployment" name:"Deployment"`
		DeploymentState struct {
			DesiredVersionId  *string `json:"DesiredVersionId" name:"DesiredVersionId"`
			ObservedVersionId *string `json:"ObservedVersionId" name:"ObservedVersionId"`
			Ready             *bool   `json:"Ready" name:"Ready"`
			Phase             *string `json:"Phase" name:"Phase"`
			Error             struct {
			} `json:"Error"`
			UpdatedAt *string `json:"UpdatedAt" name:"UpdatedAt"`
		} `json:"DeploymentState" name:"DeploymentState"`
		Network struct {
			EnablePublicAccess   *bool   `json:"EnablePublicAccess" name:"EnablePublicAccess"`
			EnableVpcAccess      *bool   `json:"EnableVpcAccess" name:"EnableVpcAccess"`
			PublicEndpoint       *string `json:"PublicEndpoint" name:"PublicEndpoint"`
			PrivateEndpoint      *string `json:"PrivateEndpoint" name:"PrivateEndpoint"`
			VpcId                *string `json:"VpcId" name:"VpcId"`
			VpcName              *string `json:"VpcName" name:"VpcName"`
			SubnetId             *string `json:"SubnetId" name:"SubnetId"`
			SubnetName           *string `json:"SubnetName" name:"SubnetName"`
			SecurityGroupId      *string `json:"SecurityGroupId" name:"SecurityGroupId"`
			SecurityGroupName    *string `json:"SecurityGroupName" name:"SecurityGroupName"`
			AvailabilityZone     *string `json:"AvailabilityZone" name:"AvailabilityZone"`
			AvailabilityZoneName *string `json:"AvailabilityZoneName" name:"AvailabilityZoneName"`
		} `json:"Network" name:"Network"`
		Access struct {
			AuthType     *string `json:"AuthType" name:"AuthType"`
			ApiKeyId     *string `json:"ApiKeyId" name:"ApiKeyId"`
			ApiKeyMasked *string `json:"ApiKeyMasked" name:"ApiKeyMasked"`
			IamRole      *string `json:"IamRole" name:"IamRole"`
		} `json:"Access" name:"Access"`
		Advanced struct {
			EnableObservability  *bool   `json:"EnableObservability" name:"EnableObservability"`
			ObservabilityUrl     *string `json:"ObservabilityUrl" name:"ObservabilityUrl"`
			ProjectName          *string `json:"ProjectName" name:"ProjectName"`
			ProjectId            *int    `json:"ProjectId" name:"ProjectId"`
			InboundIdentityAuth  *string `json:"InboundIdentityAuth" name:"InboundIdentityAuth"`
			EnvironmentVariables []struct {
				Key         *string `json:"Key" name:"Key"`
				Value       *string `json:"Value" name:"Value"`
				IsSensitive *bool   `json:"IsSensitive" name:"IsSensitive"`
			} `json:"EnvironmentVariables"`
			ModelName       *string   `json:"ModelName" name:"ModelName"`
			ModelApiBase    *string   `json:"ModelApiBase" name:"ModelApiBase"`
			ModelApiKey     *string   `json:"ModelApiKey" name:"ModelApiKey"`
			ModelDeployMode *string   `json:"ModelDeployMode" name:"ModelDeployMode"`
			Tags            []*string `json:"Tags" name:"Tags"`
			MemoryConfig    struct {
				MemorySystem      *string `json:"MemorySystem" name:"MemorySystem"`
				Mem0InstanceId    *string `json:"Mem0InstanceId" name:"Mem0InstanceId"`
				Mem0InstanceName  *string `json:"Mem0InstanceName" name:"Mem0InstanceName"`
				Mem0Region        *string `json:"Mem0Region" name:"Mem0Region"`
				LanceDbDeployMode *string `json:"LanceDbDeployMode" name:"LanceDbDeployMode"`
				LanceDbKs3Uri     *string `json:"LanceDbKs3Uri" name:"LanceDbKs3Uri"`
			} `json:"MemoryConfig"`
			IsPrivate *bool `json:"IsPrivate" name:"IsPrivate"`
		} `json:"Advanced" name:"Advanced"`
		ComponentConfig struct {
			KnowledgeBase struct {
				Id     *string `json:"Id" name:"Id"`
				Name   *string `json:"Name" name:"Name"`
				ApiKey *string `json:"ApiKey" name:"ApiKey"`
			} `json:"KnowledgeBase"`
			Memory struct {
				Id     *string `json:"Id" name:"Id"`
				Name   *string `json:"Name" name:"Name"`
				ApiKey *string `json:"ApiKey" name:"ApiKey"`
			} `json:"Memory"`
			Sandbox struct {
				Id     *string `json:"Id" name:"Id"`
				Name   *string `json:"Name" name:"Name"`
				ApiKey *string `json:"ApiKey" name:"ApiKey"`
			} `json:"Sandbox"`
			SkillWorkspace struct {
				Id     *string `json:"Id" name:"Id"`
				Name   *string `json:"Name" name:"Name"`
				ApiKey *string `json:"ApiKey" name:"ApiKey"`
			} `json:"SkillWorkspace"`
			SessionManagement struct {
				SessionResourceId *string `json:"SessionResourceId" name:"SessionResourceId"`
				Password          *string `json:"Password" name:"Password"`
			} `json:"SessionManagement"`
			A2ASpace struct {
				RuntimeProfile *string `json:"RuntimeProfile" name:"RuntimeProfile"`
			} `json:"A2ASpace"`
		} `json:"ComponentConfig" name:"ComponentConfig"`
		UiConfig struct {
			Profile *string `json:"Profile" name:"Profile"`
			Path    *string `json:"Path" name:"Path"`
			Url     *string `json:"Url" name:"Url"`
		} `json:"UiConfig" name:"UiConfig"`
	} `json:"Data"`
}

func (r *GetAgentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateAgentRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *UpdateAgentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type UpdateAgentResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		AgentId *string `json:"AgentId" name:"AgentId"`
		Status  *string `json:"Status" name:"Status"`
	} `json:"Data"`
}

func (r *UpdateAgentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAgentRequest struct {
	*ksyunhttp.BaseRequest
	AgentId *string `json:"AgentId,omitempty" name:"AgentId"`
}

func (r *DeleteAgentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteAgentResponse struct {
	*ksyunhttp.BaseResponse
}

func (r *DeleteAgentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListVersionsRequest struct {
	*ksyunhttp.BaseRequest
	AgentId  *string `json:"AgentId,omitempty" name:"AgentId"`
	Page     *int    `json:"Page,omitempty" name:"Page"`
	PageSize *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListVersionsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListVersionsResponse struct {
	*ksyunhttp.BaseResponse
}

func (r *ListVersionsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RollbackVersionRequest struct {
	*ksyunhttp.BaseRequest
	AgentId         *string `json:"AgentId,omitempty" name:"AgentId"`
	TargetVersionId *string `json:"TargetVersionId,omitempty" name:"TargetVersionId"`
	TargetTag       *string `json:"TargetTag,omitempty" name:"TargetTag"`
}

func (r *RollbackVersionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RollbackVersionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		AgentId         *string `json:"AgentId" name:"AgentId"`
		TargetVersionId *string `json:"TargetVersionId" name:"TargetVersionId"`
		Status          *string `json:"Status" name:"Status"`
		Noop            *bool   `json:"Noop" name:"Noop"`
	} `json:"Data"`
	ReasonCode *string `json:"ReasonCode" name:"ReasonCode"`
}

func (r *RollbackVersionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RollbackVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RunAgentRequest struct {
	*ksyunhttp.BaseRequest
	AgentId            *string   `json:"AgentId,omitempty" name:"AgentId"`
	Messages           []*string `json:"Messages,omitempty" name:"Messages"`
	SessionId          *string   `json:"SessionId,omitempty" name:"SessionId"`
	Model              *string   `json:"Model,omitempty" name:"Model"`
	Stream             *bool     `json:"Stream,omitempty" name:"Stream"`
	Background         *bool     `json:"Background,omitempty" name:"Background"`
	ApiFormat          *string   `json:"ApiFormat,omitempty" name:"ApiFormat"`
	ResponsesInput     *string   `json:"ResponsesInput,omitempty" name:"ResponsesInput"`
	PreviousResponseId *string   `json:"PreviousResponseId,omitempty" name:"PreviousResponseId"`
	InvocationId       *string   `json:"InvocationId,omitempty" name:"InvocationId"`
}

func (r *RunAgentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RunAgentResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      *string `json:"Data" name:"Data"`
}

func (r *RunAgentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RunAgentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeModelTypesRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *DescribeModelTypesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeModelTypesResponse struct {
	*ksyunhttp.BaseResponse
	ModelTypeList []struct {
		ModelType *string `json:"ModelType" name:"ModelType"`
	} `json:"ModelTypeList"`
}

func (r *DescribeModelTypesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeModelTypesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableEndpointQuotaLimitRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId       *string `json:"EndpointId,omitempty" name:"EndpointId"`
	QuotaLimitCycle  *string `json:"QuotaLimitCycle,omitempty" name:"QuotaLimitCycle"`
	CustomCycle      *int    `json:"CustomCycle,omitempty" name:"CustomCycle"`
	QuotaLimitAmount *int64  `json:"QuotaLimitAmount,omitempty" name:"QuotaLimitAmount"`
}

func (r *EnableEndpointQuotaLimitRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type EnableEndpointQuotaLimitResponse struct {
	*ksyunhttp.BaseResponse
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *EnableEndpointQuotaLimitResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableEndpointQuotaLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableEndpointQuotaLimitRequest struct {
	*ksyunhttp.BaseRequest
	EndpointId       *string `json:"EndpointId,omitempty" name:"EndpointId"`
	QuotaLimitCycle  *string `json:"QuotaLimitCycle,omitempty" name:"QuotaLimitCycle"`
	CustomCycle      *string `json:"CustomCycle,omitempty" name:"CustomCycle"`
	QuotaLimitAmount *string `json:"QuotaLimitAmount,omitempty" name:"QuotaLimitAmount"`
}

func (r *DisableEndpointQuotaLimitRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DisableEndpointQuotaLimitResponse struct {
	*ksyunhttp.BaseResponse
	EndpointId *string `json:"EndpointId" name:"EndpointId"`
}

func (r *DisableEndpointQuotaLimitResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableEndpointQuotaLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetQueueMemberRequest struct {
	*ksyunhttp.BaseRequest
	QueueId      *string `json:"QueueId,omitempty" name:"QueueId"`
	SubAccountId *string `json:"SubAccountId,omitempty" name:"SubAccountId"`
	Page         *int    `json:"Page,omitempty" name:"Page"`
	PageSize     *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *GetQueueMemberRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetQueueMemberResponse struct {
	*ksyunhttp.BaseResponse
	TotalCount *int `json:"TotalCount" name:"TotalCount"`
	Page       *int `json:"Page" name:"Page"`
	PageSize   *int `json:"PageSize" name:"PageSize"`
	Users      []struct {
		UserId          *string `json:"UserId" name:"UserId"`
		Permission      *string `json:"Permission" name:"Permission"`
		GPUAllocated    *string `json:"GPUAllocated" name:"GPUAllocated"`
		IsCreator       *bool   `json:"IsCreator" name:"IsCreator"`
		CPUAllocated    *int    `json:"CPUAllocated" name:"CPUAllocated"`
		MemoryAllocated *int    `json:"MemoryAllocated" name:"MemoryAllocated"`
	} `json:"Users"`
	CurrentUserPermission *string `json:"CurrentUserPermission" name:"CurrentUserPermission"`
	RequestId             *string `json:"RequestId" name:"RequestId"`
}

func (r *GetQueueMemberResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetQueueMemberResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInferencePodsRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string                        `json:"InferenceId,omitempty" name:"InferenceId"`
	Filter      []*DescribeInferencePodsFilter `json:"Filter,omitempty" name:"Filter"`
	Page        *int                           `json:"Page,omitempty" name:"Page"`
	PageSize    *int                           `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *DescribeInferencePodsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeInferencePodsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	Page       *int    `json:"Page" name:"Page"`
	PageSize   *int    `json:"PageSize" name:"PageSize"`
	Pods       []struct {
		PodName     *string `json:"PodName" name:"PodName"`
		InferenceId *string `json:"InferenceId" name:"InferenceId"`
		Namespace   *string `json:"Namespace" name:"Namespace"`
		Role        *string `json:"Role" name:"Role"`
		ClusterId   *string `json:"ClusterId" name:"ClusterId"`
		Status      *string `json:"Status" name:"Status"`
		NodeIp      *string `json:"NodeIp" name:"NodeIp"`
		StartTime   *string `json:"StartTime" name:"StartTime"`
		EndTime     *string `json:"EndTime" name:"EndTime"`
	} `json:"Pods"`
}

func (r *DescribeInferencePodsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInferencePodsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateSessionRequest struct {
	*ksyunhttp.BaseRequest
	Tags         *CreateSessionTags `json:"Tags,omitempty" name:"Tags"`
	AgentId      *string            `json:"AgentId,omitempty" name:"AgentId"`
	SessionId    *string            `json:"SessionId,omitempty" name:"SessionId"`
	ExpiresHours *int               `json:"ExpiresHours,omitempty" name:"ExpiresHours"`
}

func (r *CreateSessionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateSessionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		Session struct {
			SessionId   *string `json:"SessionId" name:"SessionId"`
			AgentId     *string `json:"AgentId" name:"AgentId"`
			UserId      *string `json:"UserId" name:"UserId"`
			Title       *string `json:"Title" name:"Title"`
			TitleSource *string `json:"TitleSource" name:"TitleSource"`
			Summary     *string `json:"Summary" name:"Summary"`
			FirstPrompt *string `json:"FirstPrompt" name:"FirstPrompt"`
			LastPrompt  *string `json:"LastPrompt" name:"LastPrompt"`
			State       struct {
			} `json:"State"`
			Version *int `json:"Version" name:"Version"`
			Tags    struct {
			} `json:"Tags"`
			TagsRevision       *int    `json:"TagsRevision" name:"TagsRevision"`
			CreatedAt          *string `json:"CreatedAt" name:"CreatedAt"`
			UpdatedAt          *string `json:"UpdatedAt" name:"UpdatedAt"`
			RuntimeSync        *string `json:"RuntimeSync" name:"RuntimeSync"`
			ActiveRunStatus    *string `json:"ActiveRunStatus" name:"ActiveRunStatus"`
			ActiveInvocationId *string `json:"ActiveInvocationId" name:"ActiveInvocationId"`
			ActiveRunMode      *string `json:"ActiveRunMode" name:"ActiveRunMode"`
			ActiveRunTrigger   *string `json:"ActiveRunTrigger" name:"ActiveRunTrigger"`
			ActiveRunUpdatedAt *string `json:"ActiveRunUpdatedAt" name:"ActiveRunUpdatedAt"`
			Model              struct {
			} `json:"Model"`
			ContextUsage struct {
			} `json:"ContextUsage"`
			TokenUsage struct {
			} `json:"TokenUsage"`
		} `json:"Session" name:"Session"`
		RuntimeSync struct {
		} `json:"RuntimeSync" name:"RuntimeSync"`
	} `json:"Data"`
}

func (r *CreateSessionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSessionRequest struct {
	*ksyunhttp.BaseRequest
	SessionId *string `json:"SessionId,omitempty" name:"SessionId"`
	Id        *string `json:"Id,omitempty" name:"Id"`
}

func (r *GetSessionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSessionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		Session struct {
			SessionId   *string `json:"SessionId" name:"SessionId"`
			AgentId     *string `json:"AgentId" name:"AgentId"`
			UserId      *string `json:"UserId" name:"UserId"`
			Title       *string `json:"Title" name:"Title"`
			TitleSource *string `json:"TitleSource" name:"TitleSource"`
			Summary     *string `json:"Summary" name:"Summary"`
			FirstPrompt *string `json:"FirstPrompt" name:"FirstPrompt"`
			LastPrompt  *string `json:"LastPrompt" name:"LastPrompt"`
			State       struct {
			} `json:"State"`
			Version *int `json:"Version" name:"Version"`
			Tags    struct {
			} `json:"Tags"`
			TagsRevision       *int    `json:"TagsRevision" name:"TagsRevision"`
			CreatedAt          *string `json:"CreatedAt" name:"CreatedAt"`
			UpdatedAt          *string `json:"UpdatedAt" name:"UpdatedAt"`
			RuntimeSync        *string `json:"RuntimeSync" name:"RuntimeSync"`
			ActiveRunStatus    *string `json:"ActiveRunStatus" name:"ActiveRunStatus"`
			ActiveInvocationId *string `json:"ActiveInvocationId" name:"ActiveInvocationId"`
			ActiveRunMode      *string `json:"ActiveRunMode" name:"ActiveRunMode"`
			ActiveRunTrigger   *string `json:"ActiveRunTrigger" name:"ActiveRunTrigger"`
			ActiveRunUpdatedAt *string `json:"ActiveRunUpdatedAt" name:"ActiveRunUpdatedAt"`
			Model              struct {
			} `json:"Model"`
			ContextUsage struct {
			} `json:"ContextUsage"`
			TokenUsage struct {
			} `json:"TokenUsage"`
		} `json:"Session" name:"Session"`
		DataSource *string `json:"DataSource" name:"DataSource"`
		Degraded   *bool   `json:"Degraded" name:"Degraded"`
	} `json:"Data"`
}

func (r *GetSessionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSessionsRequest struct {
	*ksyunhttp.BaseRequest
	TagFilters *ListSessionsTagFilters `json:"TagFilters,omitempty" name:"TagFilters"`
	TagMatch   *string                 `json:"TagMatch,omitempty" name:"TagMatch"`
	AgentId    *string                 `json:"AgentId,omitempty" name:"AgentId"`
	Page       *int                    `json:"Page,omitempty" name:"Page"`
	PageSize   *int                    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListSessionsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSessionsResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		Sessions               []*string `json:"Sessions" name:"Sessions"`
		Total                  *int      `json:"Total" name:"Total"`
		Page                   *int      `json:"Page" name:"Page"`
		PageSize               *int      `json:"PageSize" name:"PageSize"`
		DataSource             *string   `json:"DataSource" name:"DataSource"`
		Degraded               *bool     `json:"Degraded" name:"Degraded"`
		SessionContractVersion *int      `json:"SessionContractVersion" name:"SessionContractVersion"`
	} `json:"Data"`
}

func (r *ListSessionsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSessionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSessionRequest struct {
	*ksyunhttp.BaseRequest
	SessionId *string `json:"SessionId,omitempty" name:"SessionId"`
	Id        *string `json:"Id,omitempty" name:"Id"`
}

func (r *DeleteSessionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteSessionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		Deleted     *bool `json:"Deleted" name:"Deleted"`
		RuntimeSync struct {
		} `json:"RuntimeSync" name:"RuntimeSync"`
	} `json:"Data"`
}

func (r *DeleteSessionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSessionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSkillVersionsRequest struct {
	*ksyunhttp.BaseRequest
	SkillId    *string `json:"SkillId,omitempty" name:"SkillId"`
	PageNumber *int    `json:"PageNumber,omitempty" name:"PageNumber"`
	PageSize   *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListSkillVersionsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSkillVersionsResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Versions []struct {
			VersionId              *string `json:"VersionId" name:"VersionId"`
			Version                *string `json:"Version" name:"Version"`
			Status                 *string `json:"Status" name:"Status"`
			CreatedAt              *string `json:"CreatedAt" name:"CreatedAt"`
			ContentHash            *string `json:"ContentHash" name:"ContentHash"`
			ArchiveUri             *string `json:"ArchiveUri" name:"ArchiveUri"`
			RelatedSkillSpaceCount *int    `json:"RelatedSkillSpaceCount" name:"RelatedSkillSpaceCount"`
			RelatedSkillSpaces     []struct {
				SkillSpaceId   *string `json:"SkillSpaceId" name:"SkillSpaceId"`
				SkillSpaceName *string `json:"SkillSpaceName" name:"SkillSpaceName"`
				SkillSpaceDesc *string `json:"SkillSpaceDesc" name:"SkillSpaceDesc"`
			} `json:"RelatedSkillSpaces"`
		} `json:"Versions" name:"Versions"`
		Total *int `json:"Total" name:"Total"`
	} `json:"Data"`
}

func (r *ListSkillVersionsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSkillVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSkillRequest struct {
	*ksyunhttp.BaseRequest
	SkillId *string `json:"SkillId,omitempty" name:"SkillId"`
}

func (r *GetSkillRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSkillResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Id              *string `json:"Id" name:"Id"`
		Name            *string `json:"Name" name:"Name"`
		Status          *string `json:"Status" name:"Status"`
		Description     *string `json:"Description" name:"Description"`
		CreateTimeStamp *string `json:"CreateTimeStamp" name:"CreateTimeStamp"`
		UpdateTimeStamp *string `json:"UpdateTimeStamp" name:"UpdateTimeStamp"`
	} `json:"Data"`
}

func (r *GetSkillResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSkillResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSkillsRequest struct {
	*ksyunhttp.BaseRequest
	SkillId    *string `json:"SkillId,omitempty" name:"SkillId"`
	Name       *string `json:"Name,omitempty" name:"Name"`
	Status     *string `json:"Status,omitempty" name:"Status"`
	PageNumber *int    `json:"PageNumber,omitempty" name:"PageNumber"`
	PageSize   *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListSkillsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSkillsResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Items []struct {
			Id                     *string `json:"Id" name:"Id"`
			Name                   *string `json:"Name" name:"Name"`
			Status                 *string `json:"Status" name:"Status"`
			Description            *string `json:"Description" name:"Description"`
			CreateTimeStamp        *string `json:"CreateTimeStamp" name:"CreateTimeStamp"`
			UpdateTimeStamp        *string `json:"UpdateTimeStamp" name:"UpdateTimeStamp"`
			RelatedSkillSpaceCount *int    `json:"RelatedSkillSpaceCount" name:"RelatedSkillSpaceCount"`
		} `json:"Items" name:"Items"`
		TotalCount *int `json:"TotalCount" name:"TotalCount"`
	} `json:"Data"`
}

func (r *ListSkillsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSkillsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSkillSpacesRequest struct {
	*ksyunhttp.BaseRequest
	SkillspaceId *string `json:"SkillspaceId,omitempty" name:"SkillspaceId"`
	Name         *string `json:"Name,omitempty" name:"Name"`
	PageNumber   *int    `json:"PageNumber,omitempty" name:"PageNumber"`
	PageSize     *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListSkillSpacesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSkillSpacesResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Items []struct {
			Id          *string `json:"Id" name:"Id"`
			Name        *string `json:"Name" name:"Name"`
			Status      *string `json:"Status" name:"Status"`
			Description *string `json:"Description" name:"Description"`
			SkillCount  *int    `json:"SkillCount" name:"SkillCount"`
			Skills      []struct {
				SkillId          *string `json:"SkillId" name:"SkillId"`
				SkillName        *string `json:"SkillName" name:"SkillName"`
				SkillDescription *string `json:"SkillDescription" name:"SkillDescription"`
			} `json:"Skills"`
			CreateTimeStamp *string `json:"CreateTimeStamp" name:"CreateTimeStamp"`
			UpdateTimeStamp *string `json:"UpdateTimeStamp" name:"UpdateTimeStamp"`
		} `json:"Items" name:"Items"`
		TotalCount *int `json:"TotalCount" name:"TotalCount"`
	} `json:"Data"`
}

func (r *ListSkillSpacesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSkillSpacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSkillsBySkillSpaceRequest struct {
	*ksyunhttp.BaseRequest
	SkillspaceId *string `json:"SkillspaceId,omitempty" name:"SkillspaceId"`
	PageNumber   *int    `json:"PageNumber,omitempty" name:"PageNumber"`
	PageSize     *int    `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *ListSkillsBySkillSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSkillsBySkillSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Skills []struct {
			SkillId     *string `json:"SkillId" name:"SkillId"`
			Name        *string `json:"Name" name:"Name"`
			Status      *string `json:"Status" name:"Status"`
			Description *string `json:"Description" name:"Description"`
			VersionId   *string `json:"VersionId" name:"VersionId"`
			Version     *string `json:"Version" name:"Version"`
			ContentHash *string `json:"ContentHash" name:"ContentHash"`
			ArchiveUri  *string `json:"ArchiveUri" name:"ArchiveUri"`
		} `json:"Skills" name:"Skills"`
		TotalCount *int `json:"TotalCount" name:"TotalCount"`
	} `json:"Data"`
}

func (r *ListSkillsBySkillSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSkillsBySkillSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateSkillRequest struct {
	*ksyunhttp.BaseRequest
	SourceType  *string   `json:"SourceType,omitempty" name:"SourceType"`
	SourceUrl   *string   `json:"SourceUrl,omitempty" name:"SourceUrl"`
	SkillSpaces []*string `json:"SkillSpaces,omitempty" name:"SkillSpaces"`
}

func (r *CreateSkillRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateSkillResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		SkillId *string `json:"SkillId" name:"SkillId"`
		Version *string `json:"Version" name:"Version"`
	} `json:"Data"`
}

func (r *CreateSkillResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateSkillResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateSkillVersionRequest struct {
	*ksyunhttp.BaseRequest
	SourceType  *string   `json:"SourceType,omitempty" name:"SourceType"`
	SourceUrl   *string   `json:"SourceUrl,omitempty" name:"SourceUrl"`
	SkillSpaces []*string `json:"SkillSpaces,omitempty" name:"SkillSpaces"`
}

func (r *CreateSkillVersionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateSkillVersionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		SkillId *string `json:"SkillId" name:"SkillId"`
		Version *string `json:"Version" name:"Version"`
	} `json:"Data"`
}

func (r *CreateSkillVersionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateSkillVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSkillVersionTreeRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *GetSkillVersionTreeRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSkillVersionTreeResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Skills []struct {
			SkillId   *string `json:"SkillId" name:"SkillId"`
			SkillName *string `json:"SkillName" name:"SkillName"`
			Versions  []struct {
				VersionId   *string `json:"VersionId" name:"VersionId"`
				VersionName *string `json:"VersionName" name:"VersionName"`
			} `json:"Versions"`
		} `json:"Skills" name:"Skills"`
	} `json:"Data"`
}

func (r *GetSkillVersionTreeResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSkillVersionTreeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSkillUploadUrlRequest struct {
	*ksyunhttp.BaseRequest
	FileName  *string `json:"FileName,omitempty" name:"FileName"`
	SkillName *string `json:"SkillName,omitempty" name:"SkillName"`
}

func (r *GetSkillUploadUrlRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSkillUploadUrlResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Bucket     *string `json:"Bucket" name:"Bucket"`
		Region     *string `json:"Region" name:"Region"`
		ObjectKey  *string `json:"ObjectKey" name:"ObjectKey"`
		Ks3Url     *string `json:"Ks3Url" name:"Ks3Url"`
		UploadPath *string `json:"UploadPath" name:"UploadPath"`
	} `json:"Data"`
	Message *string `json:"Message" name:"Message"`
}

func (r *GetSkillUploadUrlResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSkillUploadUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSkillVersionRequest struct {
	*ksyunhttp.BaseRequest
	SkillId   *string `json:"SkillId,omitempty" name:"SkillId"`
	VersionId *string `json:"VersionId,omitempty" name:"VersionId"`
}

func (r *DeleteSkillVersionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteSkillVersionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteSkillVersionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSkillVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateSkillRequest struct {
	*ksyunhttp.BaseRequest
	SkillId     *string `json:"SkillId,omitempty" name:"SkillId"`
	Name        *string `json:"Name,omitempty" name:"Name"`
	Description *string `json:"Description,omitempty" name:"Description"`
}

func (r *UpdateSkillRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type UpdateSkillResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		SkillId *string `json:"SkillId" name:"SkillId"`
		Version *string `json:"Version" name:"Version"`
	} `json:"Data"`
}

func (r *UpdateSkillResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateSkillResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSkillRequest struct {
	*ksyunhttp.BaseRequest
	SkillId *string `json:"SkillId,omitempty" name:"SkillId"`
}

func (r *DeleteSkillRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteSkillResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteSkillResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSkillResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateSkillSpaceSkillVersionRequest struct {
	*ksyunhttp.BaseRequest
	SpaceId     *string `json:"SpaceId,omitempty" name:"SpaceId"`
	SkillId     *string `json:"SkillId,omitempty" name:"SkillId"`
	VersionName *string `json:"VersionName,omitempty" name:"VersionName"`
}

func (r *UpdateSkillSpaceSkillVersionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type UpdateSkillSpaceSkillVersionResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *UpdateSkillSpaceSkillVersionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateSkillSpaceSkillVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveSkillFromSpaceRequest struct {
	*ksyunhttp.BaseRequest
	SpaceId *string `json:"SpaceId,omitempty" name:"SpaceId"`
	SkillId *string `json:"SkillId,omitempty" name:"SkillId"`
}

func (r *RemoveSkillFromSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemoveSkillFromSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *RemoveSkillFromSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveSkillFromSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSkillSpaceRequest struct {
	*ksyunhttp.BaseRequest
	SkillSpaceId *string `json:"SkillSpaceId,omitempty" name:"SkillSpaceId"`
}

func (r *DeleteSkillSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteSkillSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteSkillSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSkillSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSkillSpaceRequest struct {
	*ksyunhttp.BaseRequest
	SkillSpaceId *string `json:"SkillSpaceId,omitempty" name:"SkillSpaceId"`
}

func (r *GetSkillSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSkillSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Data struct {
		Id              *string `json:"Id" name:"Id"`
		Name            *string `json:"Name" name:"Name"`
		Status          *string `json:"Status" name:"Status"`
		Description     *string `json:"Description" name:"Description"`
		Creator         *string `json:"Creator" name:"Creator"`
		CreateTimeStamp *string `json:"CreateTimeStamp" name:"CreateTimeStamp"`
		UpdateTimeStamp *string `json:"UpdateTimeStamp" name:"UpdateTimeStamp"`
	} `json:"Data"`
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *GetSkillSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSkillSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateSkillSpaceRequest struct {
	*ksyunhttp.BaseRequest
	Name        *string   `json:"Name,omitempty" name:"Name"`
	Description *string   `json:"Description,omitempty" name:"Description"`
	Skills      []*string `json:"Skills,omitempty" name:"Skills"`
}

func (r *CreateSkillSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateSkillSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      struct {
		Name        *string `json:"Name" name:"Name"`
		SpaceId     *string `json:"SpaceId" name:"SpaceId"`
		Description *string `json:"Description" name:"Description"`
		SkillCount  *int    `json:"SkillCount" name:"SkillCount"`
	} `json:"Data"`
}

func (r *CreateSkillSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateSkillSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyResourcePoolRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId   *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	ResourcePoolName *string `json:"ResourcePoolName,omitempty" name:"ResourcePoolName"`
	Overallocate     *bool   `json:"Overallocate,omitempty" name:"Overallocate"`
}

func (r *ModifyResourcePoolRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyResourcePoolResponse struct {
	*ksyunhttp.BaseResponse
	RequestId      *string `json:"RequestId" name:"RequestId"`
	ResourcePoolId *string `json:"ResourcePoolId" name:"ResourcePoolId"`
}

func (r *ModifyResourcePoolResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyResourcePoolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSkillDownloadUrlRequest struct {
	*ksyunhttp.BaseRequest
	SkillId   *string `json:"SkillId,omitempty" name:"SkillId"`
	VersionId *string `json:"VersionId,omitempty" name:"VersionId"`
}

func (r *GetSkillDownloadUrlRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetSkillDownloadUrlResponse struct {
	*ksyunhttp.BaseResponse
	Code    *int    `json:"Code" name:"Code"`
	Message *string `json:"Message" name:"Message"`
	Data    struct {
		DownloadUrl *string `json:"DownloadUrl" name:"DownloadUrl"`
	} `json:"Data"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *GetSkillDownloadUrlResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSkillDownloadUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeResourcePoolInstanceSpecsRequest struct {
	*ksyunhttp.BaseRequest
	ResourcePoolId *string `json:"ResourcePoolId,omitempty" name:"ResourcePoolId"`
	GPUModel       *string `json:"GPUModel,omitempty" name:"GPUModel"`
	OnlyCPU        *bool   `json:"OnlyCPU,omitempty" name:"OnlyCPU"`
}

func (r *DescribeResourcePoolInstanceSpecsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeResourcePoolInstanceSpecsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	NodeSpecs []struct {
		GPUModel       *string `json:"GPUModel" name:"GPUModel"`
		HostType       *string `json:"HostType" name:"HostType"`
		GPUCount       *int    `json:"GPUCount" name:"GPUCount"`
		CPUCores       *int    `json:"CPUCores" name:"CPUCores"`
		Memory         *string `json:"Memory" name:"Memory"`
		TotalNodes     *int    `json:"TotalNodes" name:"TotalNodes"`
		AvailableNodes *int    `json:"AvailableNodes" name:"AvailableNodes"`
	} `json:"NodeSpecs"`
}

func (r *DescribeResourcePoolInstanceSpecsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeResourcePoolInstanceSpecsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddSkillsToSkillSpaceRequest struct {
	*ksyunhttp.BaseRequest
	SkillSpaceId *string                      `json:"SkillSpaceId,omitempty" name:"SkillSpaceId"`
	Skills       *AddSkillsToSkillSpaceSkills `json:"Skills,omitempty" name:"Skills"`
}

func (r *AddSkillsToSkillSpaceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type AddSkillsToSkillSpaceResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *AddSkillsToSkillSpaceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddSkillsToSkillSpaceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInferenceAndPodEventsRequest struct {
	*ksyunhttp.BaseRequest
	InferenceId *string   `json:"InferenceId,omitempty" name:"InferenceId"`
	PodNames    []*string `json:"PodNames,omitempty" name:"PodNames"`
	SortKey     *string   `json:"SortKey,omitempty" name:"SortKey"`
	Sort        *string   `json:"Sort,omitempty" name:"Sort"`
}

func (r *DescribeInferenceAndPodEventsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeInferenceAndPodEventsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Events    []struct {
		FirstSeen *string `json:"FirstSeen" name:"FirstSeen"`
		LastSeen  *string `json:"LastSeen" name:"LastSeen"`
		Type      *string `json:"Type" name:"Type"`
		Object    struct {
			Kind            *string `json:"Kind" name:"Kind"`
			Namespace       *string `json:"Namespace" name:"Namespace"`
			Name            *string `json:"Name" name:"Name"`
			UID             *string `json:"UID" name:"UID"`
			APIVersion      *string `json:"APIVersion" name:"APIVersion"`
			ResourceVersion *string `json:"ResourceVersion" name:"ResourceVersion"`
			FieldPath       *string `json:"FieldPath" name:"FieldPath"`
		} `json:"Object" name:"Object"`
		Reason  *string `json:"Reason" name:"Reason"`
		Message *string `json:"Message" name:"Message"`
		Source  struct {
			Component *string `json:"Component" name:"Component"`
			Host      *string `json:"Host" name:"Host"`
		} `json:"Source" name:"Source"`
		Count *int `json:"Count" name:"Count"`
	} `json:"Events"`
}

func (r *DescribeInferenceAndPodEventsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeInferenceAndPodEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTrainJobAndPodEventsRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId *string   `json:"TrainJobId,omitempty" name:"TrainJobId"`
	PodNames   []*string `json:"PodNames,omitempty" name:"PodNames"`
	SortKey    *string   `json:"SortKey,omitempty" name:"SortKey"`
	Sort       *string   `json:"Sort,omitempty" name:"Sort"`
}

func (r *DescribeTrainJobAndPodEventsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTrainJobAndPodEventsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	Events    []struct {
		FirstSeen *string `json:"FirstSeen" name:"FirstSeen"`
		LastSeen  *string `json:"LastSeen" name:"LastSeen"`
		Type      *string `json:"Type" name:"Type"`
		Object    struct {
			Kind            *string `json:"Kind" name:"Kind"`
			Namespace       *string `json:"Namespace" name:"Namespace"`
			Name            *string `json:"Name" name:"Name"`
			UID             *string `json:"UID" name:"UID"`
			APIVersion      *string `json:"APIVersion" name:"APIVersion"`
			ResourceVersion *string `json:"ResourceVersion" name:"ResourceVersion"`
			FieldPath       *string `json:"FieldPath" name:"FieldPath"`
		} `json:"Object" name:"Object"`
		Reason  *string `json:"Reason" name:"Reason"`
		Message *string `json:"Message" name:"Message"`
		Source  struct {
			Component *string `json:"Component" name:"Component"`
			Host      *string `json:"Host" name:"Host"`
		} `json:"Source" name:"Source"`
		Count *int `json:"Count" name:"Count"`
	} `json:"Events"`
}

func (r *DescribeTrainJobAndPodEventsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTrainJobAndPodEventsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTerminateStopRecordsRequest struct {
	*ksyunhttp.BaseRequest
	QueueId            *string   `json:"QueueId,omitempty" name:"QueueId"`
	TerminatePolicyIds []*string `json:"TerminatePolicyIds,omitempty" name:"TerminatePolicyIds"`
	NotebookIds        []*string `json:"NotebookIds,omitempty" name:"NotebookIds"`
	StartTime          *string   `json:"StartTime,omitempty" name:"StartTime"`
	EndTime            *string   `json:"EndTime,omitempty" name:"EndTime"`
	Page               *int      `json:"Page,omitempty" name:"Page"`
	PageSize           *int      `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *DescribeTerminateStopRecordsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTerminateStopRecordsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TotalCount *int    `json:"TotalCount" name:"TotalCount"`
	Page       *int    `json:"Page" name:"Page"`
	PageSize   *int    `json:"PageSize" name:"PageSize"`
	Records    []struct {
		TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
		NotebookName      *string `json:"NotebookName" name:"NotebookName"`
		CreateUser        *string `json:"CreateUser" name:"CreateUser"`
		NotebookId        *string `json:"NotebookId" name:"NotebookId"`
		Result            *bool   `json:"Result" name:"Result"`
		Message           *string `json:"Message" name:"Message"`
		CreateTime        *string `json:"CreateTime" name:"CreateTime"`
	} `json:"Records"`
}

func (r *DescribeTerminateStopRecordsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTerminateStopRecordsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAccessGroupRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupName        *string                   `json:"AccessGroupName,omitempty" name:"AccessGroupName"`
	AccessGroupDescription *string                   `json:"AccessGroupDescription,omitempty" name:"AccessGroupDescription"`
	Users                  []*CreateAccessGroupUsers `json:"Users,omitempty" name:"Users"`
}

func (r *CreateAccessGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateAccessGroupResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *CreateAccessGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateAccessGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyAccessGroupRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId          *string                   `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	AccessGroupName        *string                   `json:"AccessGroupName,omitempty" name:"AccessGroupName"`
	AccessGroupDescription *string                   `json:"AccessGroupDescription,omitempty" name:"AccessGroupDescription"`
	Users                  []*ModifyAccessGroupUsers `json:"Users,omitempty" name:"Users"`
}

func (r *ModifyAccessGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyAccessGroupResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *ModifyAccessGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyAccessGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAccessGroupsRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId []*string                     `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Filter        []*DescribeAccessGroupsFilter `json:"Filter,omitempty" name:"Filter"`
	Page          *int                          `json:"Page,omitempty" name:"Page"`
	PageSize      *int                          `json:"PageSize,omitempty" name:"PageSize"`
}

func (r *DescribeAccessGroupsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeAccessGroupsResponse struct {
	*ksyunhttp.BaseResponse
	RequestId      *string `json:"RequestId" name:"RequestId"`
	TotalCount     *int    `json:"TotalCount" name:"TotalCount"`
	Page           *int    `json:"Page" name:"Page"`
	PageSize       *int    `json:"PageSize" name:"PageSize"`
	AccessGroupSet []struct {
		AccessGroupId   *string `json:"AccessGroupId" name:"AccessGroupId"`
		AccessGroupName *string `json:"AccessGroupName" name:"AccessGroupName"`
		Description     *string `json:"Description" name:"Description"`
		Users           []struct {
			UserId     *string `json:"UserId" name:"UserId"`
			Permission *string `json:"Permission" name:"Permission"`
		} `json:"Users" name:"Users"`
		CreateTime *string `json:"CreateTime" name:"CreateTime"`
		CreateUser *string `json:"CreateUser" name:"CreateUser"`
	} `json:"AccessGroupSet"`
}

func (r *DescribeAccessGroupsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeAccessGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAccessGroupAssociatedPermissionRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	ResourceType  *string `json:"ResourceType,omitempty" name:"ResourceType"`
}

func (r *DescribeAccessGroupAssociatedPermissionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeAccessGroupAssociatedPermissionResponse struct {
	*ksyunhttp.BaseResponse
	RequestId               *string `json:"RequestId" name:"RequestId"`
	AssociatedPermissionSet []struct {
		AssociatedPermissionId *string `json:"AssociatedPermissionId" name:"AssociatedPermissionId"`
		ResourceType           *string `json:"ResourceType" name:"ResourceType"`
		ResourceInfo           struct {
			ResourceName *string `json:"ResourceName" name:"ResourceName"`
			ResourceId   *string `json:"ResourceId" name:"ResourceId"`
		} `json:"ResourceInfo" name:"ResourceInfo"`
	} `json:"AssociatedPermissionSet"`
}

func (r *DescribeAccessGroupAssociatedPermissionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeAccessGroupAssociatedPermissionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAccessGroupRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
}

func (r *DeleteAccessGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteAccessGroupResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *DeleteAccessGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteAccessGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddAccessGroupMembersRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId *string                       `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	Users         []*AddAccessGroupMembersUsers `json:"Users,omitempty" name:"Users"`
}

func (r *AddAccessGroupMembersRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type AddAccessGroupMembersResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *AddAccessGroupMembersResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddAccessGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveAccessGroupMembersRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId *string   `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	UserIds       []*string `json:"UserIds,omitempty" name:"UserIds"`
}

func (r *RemoveAccessGroupMembersRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemoveAccessGroupMembersResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *RemoveAccessGroupMembersResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveAccessGroupMembersResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyAccessGroupMemberRoleRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	KsyunUserId   *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *ModifyAccessGroupMemberRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyAccessGroupMemberRoleResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *ModifyAccessGroupMemberRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyAccessGroupMemberRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAccessGroupAssociatedPermissionRequest struct {
	*ksyunhttp.BaseRequest
	AccessGroupId        *string `json:"AccessGroupId,omitempty" name:"AccessGroupId"`
	AssociatedResourceId *string `json:"AssociatedResourceId,omitempty" name:"AssociatedResourceId"`
}

func (r *DeleteAccessGroupAssociatedPermissionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteAccessGroupAssociatedPermissionResponse struct {
	*ksyunhttp.BaseResponse
	RequestId     *string `json:"RequestId" name:"RequestId"`
	AccessGroupId *string `json:"AccessGroupId" name:"AccessGroupId"`
}

func (r *DeleteAccessGroupAssociatedPermissionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteAccessGroupAssociatedPermissionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetAccountBillRulesRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *GetAccountBillRulesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetAccountBillRulesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	StockData *bool   `json:"StockData" name:"StockData"`
	Data      []struct {
		ModelName          *string `json:"ModelName" name:"ModelName"`
		LowPriceAvailable  *bool   `json:"LowPriceAvailable" name:"LowPriceAvailable"`
		HighPriceAvailable *bool   `json:"HighPriceAvailable" name:"HighPriceAvailable"`
	} `json:"Data"`
}

func (r *GetAccountBillRulesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetAccountBillRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ResumeRunRequest struct {
	*ksyunhttp.BaseRequest
	AgentId                  *string `json:"AgentId,omitempty" name:"AgentId"`
	SessionId                *string `json:"SessionId,omitempty" name:"SessionId"`
	RunId                    *string `json:"RunId,omitempty" name:"RunId"`
	CheckpointId             *string `json:"CheckpointId,omitempty" name:"CheckpointId"`
	ResumeAttemptId          *string `json:"ResumeAttemptId,omitempty" name:"ResumeAttemptId"`
	InvocationId             *string `json:"InvocationId,omitempty" name:"InvocationId"`
	Stream                   *bool   `json:"Stream,omitempty" name:"Stream"`
	Background               *bool   `json:"Background,omitempty" name:"Background"`
	Model                    *string `json:"Model,omitempty" name:"Model"`
	ResumeInstructionEnabled *bool   `json:"ResumeInstructionEnabled,omitempty" name:"ResumeInstructionEnabled"`
	ResumeInstruction        *string `json:"ResumeInstruction,omitempty" name:"ResumeInstruction"`
}

func (r *ResumeRunRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ResumeRunResponse struct {
	*ksyunhttp.BaseResponse
}

func (r *ResumeRunResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ResumeRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSessionMessagesRequest struct {
	*ksyunhttp.BaseRequest
	AgentId            *string `json:"AgentId,omitempty" name:"AgentId"`
	SessionId          *string `json:"SessionId,omitempty" name:"SessionId"`
	AfterSeqId         *int    `json:"AfterSeqId,omitempty" name:"AfterSeqId"`
	BeforeSeqId        *int    `json:"BeforeSeqId,omitempty" name:"BeforeSeqId"`
	CursorSource       *string `json:"CursorSource,omitempty" name:"CursorSource"`
	HistoryEpoch       *string `json:"HistoryEpoch,omitempty" name:"HistoryEpoch"`
	SnapshotSeqId      *int    `json:"SnapshotSeqId,omitempty" name:"SnapshotSeqId"`
	Limit              *int    `json:"Limit,omitempty" name:"Limit"`
	IncludeReasoning   *bool   `json:"IncludeReasoning,omitempty" name:"IncludeReasoning"`
	IncludeToolEvents  *bool   `json:"IncludeToolEvents,omitempty" name:"IncludeToolEvents"`
	IncludeAttachments *bool   `json:"IncludeAttachments,omitempty" name:"IncludeAttachments"`
}

func (r *ListSessionMessagesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListSessionMessagesResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Action    *string `json:"Action" name:"Action"`
	Data      struct {
		SessionId           *string   `json:"SessionId" name:"SessionId"`
		Messages            []*string `json:"Messages" name:"Messages"`
		LatestSeqId         *int      `json:"LatestSeqId" name:"LatestSeqId"`
		HasMore             *bool     `json:"HasMore" name:"HasMore"`
		NextCursor          *int      `json:"NextCursor" name:"NextCursor"`
		SnapshotSeqId       *int      `json:"SnapshotSeqId" name:"SnapshotSeqId"`
		HistoryEpoch        *string   `json:"HistoryEpoch" name:"HistoryEpoch"`
		PersistenceDegraded *bool     `json:"PersistenceDegraded" name:"PersistenceDegraded"`
	} `json:"Data"`
}

func (r *ListSessionMessagesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSessionMessagesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CancelRunRequest struct {
	*ksyunhttp.BaseRequest
	AgentId      *string `json:"AgentId,omitempty" name:"AgentId"`
	SessionId    *string `json:"SessionId,omitempty" name:"SessionId"`
	InvocationId *string `json:"InvocationId,omitempty" name:"InvocationId"`
	ScopeId      *string `json:"ScopeId,omitempty" name:"ScopeId"`
	ClientToken  *string `json:"ClientToken,omitempty" name:"ClientToken"`
}

func (r *CancelRunRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CancelRunResponse struct {
	*ksyunhttp.BaseResponse
	Code      *int    `json:"Code" name:"Code"`
	Message   *string `json:"Message" name:"Message"`
	RequestId *string `json:"RequestId" name:"RequestId"`
	Data      *string `json:"Data" name:"Data"`
}

func (r *CancelRunResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CancelRunResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateUsageDownloadTaskRequest struct {
	*ksyunhttp.BaseRequest
	StartTimestamp *int64                         `json:"StartTimestamp,omitempty" name:"StartTimestamp"`
	EndTimestamp   *int64                         `json:"EndTimestamp,omitempty" name:"EndTimestamp"`
	Filter         *CreateUsageDownloadTaskFilter `json:"Filter,omitempty" name:"Filter"`
}

func (r *CreateUsageDownloadTaskRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateUsageDownloadTaskResponse struct {
	*ksyunhttp.BaseResponse
	TaskId          *string `json:"TaskId" name:"TaskId"`
	CreateTimestamp *int64  `json:"CreateTimestamp" name:"CreateTimestamp"`
}

func (r *CreateUsageDownloadTaskResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateUsageDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetUsageDownloadTaskRequest struct {
	*ksyunhttp.BaseRequest
	TaskId *string `json:"TaskId,omitempty" name:"TaskId"`
}

func (r *GetUsageDownloadTaskRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetUsageDownloadTaskResponse struct {
	*ksyunhttp.BaseResponse
	Result struct {
		TaskId         *string `json:"TaskId" name:"TaskId"`
		Status         *string `json:"Status" name:"Status"`
		StartTimestamp *int64  `json:"StartTimestamp" name:"StartTimestamp"`
		EndTimestamp   *int64  `json:"EndTimestamp" name:"EndTimestamp"`
	} `json:"Result"`
	File struct {
		DownloadUrl         *string `json:"DownloadUrl" name:"DownloadUrl"`
		FileExpireTimestamp *int64  `json:"FileExpireTimestamp" name:"FileExpireTimestamp"`
	} `json:"File"`
}

func (r *GetUsageDownloadTaskResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetUsageDownloadTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddStorageConfigAccessRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	KsyunUserId     *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId   *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
	Permission      *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *AddStorageConfigAccessRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type AddStorageConfigAccessResponse struct {
	*ksyunhttp.BaseResponse
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
	RequestId       *string `json:"RequestId" name:"RequestId"`
}

func (r *AddStorageConfigAccessResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddStorageConfigAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyStorageConfigAccessRoleRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	KsyunUserId     *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId   *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
	Permission      *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *ModifyStorageConfigAccessRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyStorageConfigAccessRoleResponse struct {
	*ksyunhttp.BaseResponse
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
	RequestId       *string `json:"RequestId" name:"RequestId"`
}

func (r *ModifyStorageConfigAccessRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyStorageConfigAccessRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveStorageConfigAccessRequest struct {
	*ksyunhttp.BaseRequest
	StorageConfigId *string `json:"StorageConfigId,omitempty" name:"StorageConfigId"`
	KsyunUserId     *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId   *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
}

func (r *RemoveStorageConfigAccessRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemoveStorageConfigAccessResponse struct {
	*ksyunhttp.BaseResponse
	RequestId       *string `json:"RequestId" name:"RequestId"`
	StorageConfigId *string `json:"StorageConfigId" name:"StorageConfigId"`
}

func (r *RemoveStorageConfigAccessResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveStorageConfigAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckKlogServiceStatusRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *CheckKlogServiceStatusRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CheckKlogServiceStatusResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	UserStatus *int    `json:"UserStatus" name:"UserStatus"`
	UserId     *string `json:"UserId" name:"UserId"`
}

func (r *CheckKlogServiceStatusResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckKlogServiceStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateLogPoolConfigRequest struct {
	*ksyunhttp.BaseRequest
	ProjectName *string `json:"ProjectName,omitempty" name:"ProjectName"`
	LogPoolName *string `json:"LogPoolName,omitempty" name:"LogPoolName"`
	ModelName   *string `json:"ModelName,omitempty" name:"ModelName"`
	EndpointId  *string `json:"EndpointId,omitempty" name:"EndpointId"`
	Region      *string `json:"Region,omitempty" name:"Region"`
}

func (r *CreateLogPoolConfigRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type CreateLogPoolConfigResponse struct {
	*ksyunhttp.BaseResponse
	RequestID *string `json:"RequestID" name:"RequestID"`
}

func (r *CreateLogPoolConfigResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateLogPoolConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteLogPoolConfigRequest struct {
	*ksyunhttp.BaseRequest
	ProjectName *string `json:"ProjectName,omitempty" name:"ProjectName"`
	LogPoolName *string `json:"LogPoolName,omitempty" name:"LogPoolName"`
	ModelName   *string `json:"ModelName,omitempty" name:"ModelName"`
	EndpointId  *string `json:"EndpointId,omitempty" name:"EndpointId"`
	Region      *string `json:"Region,omitempty" name:"Region"`
}

func (r *DeleteLogPoolConfigRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DeleteLogPoolConfigResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
}

func (r *DeleteLogPoolConfigResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteLogPoolConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddImageAccessRequest struct {
	*ksyunhttp.BaseRequest
	ImageId       *string `json:"ImageId,omitempty" name:"ImageId"`
	KsyunUserId   *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *AddImageAccessRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type AddImageAccessResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *AddImageAccessResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddImageAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyImageAccessRoleRequest struct {
	*ksyunhttp.BaseRequest
	ImageId       *string `json:"ImageId,omitempty" name:"ImageId"`
	KsyunUserId   *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
	Permission    *string `json:"Permission,omitempty" name:"Permission"`
}

func (r *ModifyImageAccessRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ModifyImageAccessRoleResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *ModifyImageAccessRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyImageAccessRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveImageAccessRequest struct {
	*ksyunhttp.BaseRequest
	ImageId       *string `json:"ImageId,omitempty" name:"ImageId"`
	KsyunUserId   *string `json:"KsyunUserId,omitempty" name:"KsyunUserId"`
	SharedGroupId *string `json:"SharedGroupId,omitempty" name:"SharedGroupId"`
}

func (r *RemoveImageAccessRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemoveImageAccessResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	ImageId   *string `json:"ImageId" name:"ImageId"`
}

func (r *RemoveImageAccessResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveImageAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemovePhysicalQueueInstancesRequest struct {
	*ksyunhttp.BaseRequest
	QueueId     *string   `json:"QueueId,omitempty" name:"QueueId"`
	InstanceIds []*string `json:"InstanceIds,omitempty" name:"InstanceIds"`
}

func (r *RemovePhysicalQueueInstancesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type RemovePhysicalQueueInstancesResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	QueueId   *string `json:"QueueId" name:"QueueId"`
}

func (r *RemovePhysicalQueueInstancesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemovePhysicalQueueInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNotebookTimeLineRequest struct {
	*ksyunhttp.BaseRequest
	NotebookId *string `json:"NotebookId,omitempty" name:"NotebookId"`
}

func (r *DescribeNotebookTimeLineRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeNotebookTimeLineResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	NotebookId *string `json:"NotebookId" name:"NotebookId"`
	EventList  []struct {
		Mode        *string `json:"Mode" name:"Mode"`
		Action      *string `json:"Action" name:"Action"`
		Reason      *string `json:"Reason" name:"Reason"`
		Operator    *string `json:"Operator" name:"Operator"`
		EventTime   *string `json:"EventTime" name:"EventTime"`
		StartTimes  *int    `json:"StartTimes" name:"StartTimes"`
		EventDetail struct {
			TerminatePolicyId *string `json:"TerminatePolicyId" name:"TerminatePolicyId"`
		} `json:"EventDetail" name:"EventDetail"`
	} `json:"EventList"`
}

func (r *DescribeNotebookTimeLineResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNotebookTimeLineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeTrainJobTimeLineRequest struct {
	*ksyunhttp.BaseRequest
	TrainJobId *string `json:"TrainJobId,omitempty" name:"TrainJobId"`
}

func (r *DescribeTrainJobTimeLineRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type DescribeTrainJobTimeLineResponse struct {
	*ksyunhttp.BaseResponse
	RequestId  *string `json:"RequestId" name:"RequestId"`
	TrainJobId *string `json:"TrainJobId" name:"TrainJobId"`
	EventList  []struct {
		Mode       *string `json:"Mode" name:"Mode"`
		Action     *string `json:"Action" name:"Action"`
		Reason     *string `json:"Reason" name:"Reason"`
		Operator   *string `json:"Operator" name:"Operator"`
		EventTime  *string `json:"EventTime" name:"EventTime"`
		StartTimes *int    `json:"StartTimes" name:"StartTimes"`
	} `json:"EventList"`
}

func (r *DescribeTrainJobTimeLineResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeTrainJobTimeLineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetComponentObservabilityOverviewRequest struct {
	*ksyunhttp.BaseRequest
	ComponentType   *string `json:"ComponentType,omitempty" name:"ComponentType"`
	StartTime       *int    `json:"StartTime,omitempty" name:"StartTime"`
	EndTime         *int    `json:"EndTime,omitempty" name:"EndTime"`
	IntervalSeconds *int    `json:"IntervalSeconds,omitempty" name:"IntervalSeconds"`
}

func (r *GetComponentObservabilityOverviewRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetComponentObservabilityOverviewResponse struct {
	*ksyunhttp.BaseResponse
	Code *int `json:"Code" name:"Code"`
}

func (r *GetComponentObservabilityOverviewResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetComponentObservabilityOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListComponentStatsRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *ListComponentStatsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type ListComponentStatsResponse struct {
	*ksyunhttp.BaseResponse
	Code *int `json:"Code" name:"Code"`
}

func (r *ListComponentStatsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListComponentStatsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BatchModifyQueueUserQuotaRequest struct {
	*ksyunhttp.BaseRequest
	QueueId    *string                                `json:"QueueId,omitempty" name:"QueueId"`
	QuotaItems []*BatchModifyQueueUserQuotaQuotaItems `json:"QuotaItems,omitempty" name:"QuotaItems"`
}

func (r *BatchModifyQueueUserQuotaRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type BatchModifyQueueUserQuotaResponse struct {
	*ksyunhttp.BaseResponse
	RequestId *string `json:"RequestId" name:"RequestId"`
	QueueId   *string `json:"QueueId" name:"QueueId"`
}

func (r *BatchModifyQueueUserQuotaResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *BatchModifyQueueUserQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetKsxcConnectionRequest struct {
	*ksyunhttp.BaseRequest
}

func (r *GetKsxcConnectionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type GetKsxcConnectionResponse struct {
	*ksyunhttp.BaseResponse
}

func (r *GetKsxcConnectionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetKsxcConnectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}
