# RotatePagesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Angle** | **int32** | Degrees to rotate each page clockwise (-90 is anticlockwise), added to its current rotation. | 
**Pages** | Pointer to **string** | The pages to use, such as `1-3,5,8-z` (`z` is the last page). Default every page. | [optional] 

## Methods

### NewRotatePagesRequest

`func NewRotatePagesRequest(input JobSourceInput, angle int32, ) *RotatePagesRequest`

NewRotatePagesRequest instantiates a new RotatePagesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRotatePagesRequestWithDefaults

`func NewRotatePagesRequestWithDefaults() *RotatePagesRequest`

NewRotatePagesRequestWithDefaults instantiates a new RotatePagesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *RotatePagesRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *RotatePagesRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *RotatePagesRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *RotatePagesRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *RotatePagesRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *RotatePagesRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *RotatePagesRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *RotatePagesRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *RotatePagesRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *RotatePagesRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *RotatePagesRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetAngle

`func (o *RotatePagesRequest) GetAngle() int32`

GetAngle returns the Angle field if non-nil, zero value otherwise.

### GetAngleOk

`func (o *RotatePagesRequest) GetAngleOk() (*int32, bool)`

GetAngleOk returns a tuple with the Angle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAngle

`func (o *RotatePagesRequest) SetAngle(v int32)`

SetAngle sets Angle field to given value.


### GetPages

`func (o *RotatePagesRequest) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *RotatePagesRequest) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *RotatePagesRequest) SetPages(v string)`

SetPages sets Pages field to given value.

### HasPages

`func (o *RotatePagesRequest) HasPages() bool`

HasPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


