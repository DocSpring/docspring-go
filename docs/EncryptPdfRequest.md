# EncryptPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**UserPassword** | Pointer to **string** | The password the PDF needs to open. Without it, the PDF opens without one and the permissions still apply. | [optional] 
**OwnerPassword** | Pointer to **string** | The password that lifts the permissions. Without it, a random one that nobody knows. | [optional] 
**Permissions** | Pointer to [**PdfPermissionsInput**](PdfPermissionsInput.md) | What someone who opens the PDF can do. Everything is allowed by default. | [optional] 

## Methods

### NewEncryptPdfRequest

`func NewEncryptPdfRequest(input JobSourceInput, ) *EncryptPdfRequest`

NewEncryptPdfRequest instantiates a new EncryptPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEncryptPdfRequestWithDefaults

`func NewEncryptPdfRequestWithDefaults() *EncryptPdfRequest`

NewEncryptPdfRequestWithDefaults instantiates a new EncryptPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *EncryptPdfRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *EncryptPdfRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *EncryptPdfRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *EncryptPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *EncryptPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *EncryptPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *EncryptPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *EncryptPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *EncryptPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *EncryptPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *EncryptPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetUserPassword

`func (o *EncryptPdfRequest) GetUserPassword() string`

GetUserPassword returns the UserPassword field if non-nil, zero value otherwise.

### GetUserPasswordOk

`func (o *EncryptPdfRequest) GetUserPasswordOk() (*string, bool)`

GetUserPasswordOk returns a tuple with the UserPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserPassword

`func (o *EncryptPdfRequest) SetUserPassword(v string)`

SetUserPassword sets UserPassword field to given value.

### HasUserPassword

`func (o *EncryptPdfRequest) HasUserPassword() bool`

HasUserPassword returns a boolean if a field has been set.

### GetOwnerPassword

`func (o *EncryptPdfRequest) GetOwnerPassword() string`

GetOwnerPassword returns the OwnerPassword field if non-nil, zero value otherwise.

### GetOwnerPasswordOk

`func (o *EncryptPdfRequest) GetOwnerPasswordOk() (*string, bool)`

GetOwnerPasswordOk returns a tuple with the OwnerPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerPassword

`func (o *EncryptPdfRequest) SetOwnerPassword(v string)`

SetOwnerPassword sets OwnerPassword field to given value.

### HasOwnerPassword

`func (o *EncryptPdfRequest) HasOwnerPassword() bool`

HasOwnerPassword returns a boolean if a field has been set.

### GetPermissions

`func (o *EncryptPdfRequest) GetPermissions() PdfPermissionsInput`

GetPermissions returns the Permissions field if non-nil, zero value otherwise.

### GetPermissionsOk

`func (o *EncryptPdfRequest) GetPermissionsOk() (*PdfPermissionsInput, bool)`

GetPermissionsOk returns a tuple with the Permissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissions

`func (o *EncryptPdfRequest) SetPermissions(v PdfPermissionsInput)`

SetPermissions sets Permissions field to given value.

### HasPermissions

`func (o *EncryptPdfRequest) HasPermissions() bool`

HasPermissions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


