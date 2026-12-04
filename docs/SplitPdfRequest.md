# SplitPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**PagesPerFile** | Pointer to **int32** | Split into files of this many pages (the last one can have fewer). Default 1, a file per page. | [optional] 
**Ranges** | Pointer to **[]string** | One file per range instead, in order, such as `["1-2", "3-z"]`. Pages can be in more than one range. Don't send it with `pages_per_file`. | [optional] 

## Methods

### NewSplitPdfRequest

`func NewSplitPdfRequest(input JobSourceInput, ) *SplitPdfRequest`

NewSplitPdfRequest instantiates a new SplitPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplitPdfRequestWithDefaults

`func NewSplitPdfRequestWithDefaults() *SplitPdfRequest`

NewSplitPdfRequestWithDefaults instantiates a new SplitPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *SplitPdfRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *SplitPdfRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *SplitPdfRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *SplitPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *SplitPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *SplitPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *SplitPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *SplitPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *SplitPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *SplitPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *SplitPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetPagesPerFile

`func (o *SplitPdfRequest) GetPagesPerFile() int32`

GetPagesPerFile returns the PagesPerFile field if non-nil, zero value otherwise.

### GetPagesPerFileOk

`func (o *SplitPdfRequest) GetPagesPerFileOk() (*int32, bool)`

GetPagesPerFileOk returns a tuple with the PagesPerFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagesPerFile

`func (o *SplitPdfRequest) SetPagesPerFile(v int32)`

SetPagesPerFile sets PagesPerFile field to given value.

### HasPagesPerFile

`func (o *SplitPdfRequest) HasPagesPerFile() bool`

HasPagesPerFile returns a boolean if a field has been set.

### GetRanges

`func (o *SplitPdfRequest) GetRanges() []string`

GetRanges returns the Ranges field if non-nil, zero value otherwise.

### GetRangesOk

`func (o *SplitPdfRequest) GetRangesOk() (*[]string, bool)`

GetRangesOk returns a tuple with the Ranges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRanges

`func (o *SplitPdfRequest) SetRanges(v []string)`

SetRanges sets Ranges field to given value.

### HasRanges

`func (o *SplitPdfRequest) HasRanges() bool`

HasRanges returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


