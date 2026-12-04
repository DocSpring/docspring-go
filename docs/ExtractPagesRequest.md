# ExtractPagesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Pages** | **string** | The pages, in the order they go in the new PDF, such as `1-3,5` or `z-1` (every page backwards, `z` is the last page). A page can be listed twice. Pages left out are removed. | 

## Methods

### NewExtractPagesRequest

`func NewExtractPagesRequest(input JobSourceInput, pages string, ) *ExtractPagesRequest`

NewExtractPagesRequest instantiates a new ExtractPagesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExtractPagesRequestWithDefaults

`func NewExtractPagesRequestWithDefaults() *ExtractPagesRequest`

NewExtractPagesRequestWithDefaults instantiates a new ExtractPagesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *ExtractPagesRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *ExtractPagesRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *ExtractPagesRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *ExtractPagesRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ExtractPagesRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ExtractPagesRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ExtractPagesRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *ExtractPagesRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *ExtractPagesRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *ExtractPagesRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *ExtractPagesRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetPages

`func (o *ExtractPagesRequest) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *ExtractPagesRequest) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *ExtractPagesRequest) SetPages(v string)`

SetPages sets Pages field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


