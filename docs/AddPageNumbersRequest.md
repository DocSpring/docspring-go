# AddPageNumbersRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Text** | Pointer to **string** | The label, where `{page}` is the page's number and `{total}` the last number. Default `Page {page} of {total}`. Latin letters, numbers and punctuation (the Windows-1252 characters). | [optional] 
**Position** | Pointer to [**PageNumberPosition**](PageNumberPosition.md) | Where the number goes. Default `bottom_center`. | [optional] 
**FontSize** | Pointer to **float32** | The text's size in points. Default 10. | [optional] 
**StartAt** | Pointer to **int32** | The first numbered page's number. Default 1. | [optional] 
**Pages** | Pointer to **string** | The pages to number, such as `2-z` to skip a cover page. Default every page. | [optional] 

## Methods

### NewAddPageNumbersRequest

`func NewAddPageNumbersRequest(input JobSourceInput, ) *AddPageNumbersRequest`

NewAddPageNumbersRequest instantiates a new AddPageNumbersRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddPageNumbersRequestWithDefaults

`func NewAddPageNumbersRequestWithDefaults() *AddPageNumbersRequest`

NewAddPageNumbersRequestWithDefaults instantiates a new AddPageNumbersRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *AddPageNumbersRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *AddPageNumbersRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *AddPageNumbersRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *AddPageNumbersRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *AddPageNumbersRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *AddPageNumbersRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *AddPageNumbersRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *AddPageNumbersRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *AddPageNumbersRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *AddPageNumbersRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *AddPageNumbersRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetText

`func (o *AddPageNumbersRequest) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *AddPageNumbersRequest) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *AddPageNumbersRequest) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *AddPageNumbersRequest) HasText() bool`

HasText returns a boolean if a field has been set.

### GetPosition

`func (o *AddPageNumbersRequest) GetPosition() PageNumberPosition`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *AddPageNumbersRequest) GetPositionOk() (*PageNumberPosition, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *AddPageNumbersRequest) SetPosition(v PageNumberPosition)`

SetPosition sets Position field to given value.

### HasPosition

`func (o *AddPageNumbersRequest) HasPosition() bool`

HasPosition returns a boolean if a field has been set.

### GetFontSize

`func (o *AddPageNumbersRequest) GetFontSize() float32`

GetFontSize returns the FontSize field if non-nil, zero value otherwise.

### GetFontSizeOk

`func (o *AddPageNumbersRequest) GetFontSizeOk() (*float32, bool)`

GetFontSizeOk returns a tuple with the FontSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSize

`func (o *AddPageNumbersRequest) SetFontSize(v float32)`

SetFontSize sets FontSize field to given value.

### HasFontSize

`func (o *AddPageNumbersRequest) HasFontSize() bool`

HasFontSize returns a boolean if a field has been set.

### GetStartAt

`func (o *AddPageNumbersRequest) GetStartAt() int32`

GetStartAt returns the StartAt field if non-nil, zero value otherwise.

### GetStartAtOk

`func (o *AddPageNumbersRequest) GetStartAtOk() (*int32, bool)`

GetStartAtOk returns a tuple with the StartAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartAt

`func (o *AddPageNumbersRequest) SetStartAt(v int32)`

SetStartAt sets StartAt field to given value.

### HasStartAt

`func (o *AddPageNumbersRequest) HasStartAt() bool`

HasStartAt returns a boolean if a field has been set.

### GetPages

`func (o *AddPageNumbersRequest) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *AddPageNumbersRequest) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *AddPageNumbersRequest) SetPages(v string)`

SetPages sets Pages field to given value.

### HasPages

`func (o *AddPageNumbersRequest) HasPages() bool`

HasPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


