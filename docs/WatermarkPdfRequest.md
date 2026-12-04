# WatermarkPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Text** | **string** | The watermark's text, such as `CONFIDENTIAL`. Latin letters, numbers and punctuation (the Windows-1252 characters). | 
**FontSize** | Pointer to **float32** | The text's size in points. Default the largest size up to 96 that fits across the page. | [optional] 
**Color** | Pointer to **string** | The text color, such as `#cc0000`. Default `#888888`. | [optional] 
**Opacity** | Pointer to **float32** | From 0.05 (faint) to 1 (solid). Default 0.25. | [optional] 
**Angle** | Pointer to **float32** | Degrees to turn the text anticlockwise. Default 45. | [optional] 
**Layer** | Pointer to [**WatermarkLayer**](WatermarkLayer.md) | `over` the page content (the default), or `under` it, where opaque content hides it. | [optional] 
**Pages** | Pointer to **string** | The pages to use, such as `1-3,5,8-z` (`z` is the last page). Default every page. | [optional] 

## Methods

### NewWatermarkPdfRequest

`func NewWatermarkPdfRequest(input JobSourceInput, text string, ) *WatermarkPdfRequest`

NewWatermarkPdfRequest instantiates a new WatermarkPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWatermarkPdfRequestWithDefaults

`func NewWatermarkPdfRequestWithDefaults() *WatermarkPdfRequest`

NewWatermarkPdfRequestWithDefaults instantiates a new WatermarkPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *WatermarkPdfRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *WatermarkPdfRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *WatermarkPdfRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *WatermarkPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *WatermarkPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *WatermarkPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *WatermarkPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *WatermarkPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *WatermarkPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *WatermarkPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *WatermarkPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetText

`func (o *WatermarkPdfRequest) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *WatermarkPdfRequest) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *WatermarkPdfRequest) SetText(v string)`

SetText sets Text field to given value.


### GetFontSize

`func (o *WatermarkPdfRequest) GetFontSize() float32`

GetFontSize returns the FontSize field if non-nil, zero value otherwise.

### GetFontSizeOk

`func (o *WatermarkPdfRequest) GetFontSizeOk() (*float32, bool)`

GetFontSizeOk returns a tuple with the FontSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSize

`func (o *WatermarkPdfRequest) SetFontSize(v float32)`

SetFontSize sets FontSize field to given value.

### HasFontSize

`func (o *WatermarkPdfRequest) HasFontSize() bool`

HasFontSize returns a boolean if a field has been set.

### GetColor

`func (o *WatermarkPdfRequest) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *WatermarkPdfRequest) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *WatermarkPdfRequest) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *WatermarkPdfRequest) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetOpacity

`func (o *WatermarkPdfRequest) GetOpacity() float32`

GetOpacity returns the Opacity field if non-nil, zero value otherwise.

### GetOpacityOk

`func (o *WatermarkPdfRequest) GetOpacityOk() (*float32, bool)`

GetOpacityOk returns a tuple with the Opacity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpacity

`func (o *WatermarkPdfRequest) SetOpacity(v float32)`

SetOpacity sets Opacity field to given value.

### HasOpacity

`func (o *WatermarkPdfRequest) HasOpacity() bool`

HasOpacity returns a boolean if a field has been set.

### GetAngle

`func (o *WatermarkPdfRequest) GetAngle() float32`

GetAngle returns the Angle field if non-nil, zero value otherwise.

### GetAngleOk

`func (o *WatermarkPdfRequest) GetAngleOk() (*float32, bool)`

GetAngleOk returns a tuple with the Angle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAngle

`func (o *WatermarkPdfRequest) SetAngle(v float32)`

SetAngle sets Angle field to given value.

### HasAngle

`func (o *WatermarkPdfRequest) HasAngle() bool`

HasAngle returns a boolean if a field has been set.

### GetLayer

`func (o *WatermarkPdfRequest) GetLayer() WatermarkLayer`

GetLayer returns the Layer field if non-nil, zero value otherwise.

### GetLayerOk

`func (o *WatermarkPdfRequest) GetLayerOk() (*WatermarkLayer, bool)`

GetLayerOk returns a tuple with the Layer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayer

`func (o *WatermarkPdfRequest) SetLayer(v WatermarkLayer)`

SetLayer sets Layer field to given value.

### HasLayer

`func (o *WatermarkPdfRequest) HasLayer() bool`

HasLayer returns a boolean if a field has been set.

### GetPages

`func (o *WatermarkPdfRequest) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *WatermarkPdfRequest) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *WatermarkPdfRequest) SetPages(v string)`

SetPages sets Pages field to given value.

### HasPages

`func (o *WatermarkPdfRequest) HasPages() bool`

HasPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


