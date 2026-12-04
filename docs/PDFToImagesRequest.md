# PDFToImagesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Format** | Pointer to [**ImageFormat**](ImageFormat.md) | `png` (the default) or `jpg`. | [optional] 
**Dpi** | Pointer to **int32** | The images' resolution in dots per inch. Default 150 (1275 by 1650 pixels for a Letter page). | [optional] 
**Quality** | Pointer to **int32** | For `jpg` only (a 422 with `png`), from 1 (smallest) to 100 (best). Default 90. | [optional] 
**Pages** | Pointer to **string** | The pages to use, such as `1-3,5,8-z` (`z` is the last page). Default every page. | [optional] 

## Methods

### NewPDFToImagesRequest

`func NewPDFToImagesRequest(input JobSourceInput, ) *PDFToImagesRequest`

NewPDFToImagesRequest instantiates a new PDFToImagesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPDFToImagesRequestWithDefaults

`func NewPDFToImagesRequestWithDefaults() *PDFToImagesRequest`

NewPDFToImagesRequestWithDefaults instantiates a new PDFToImagesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *PDFToImagesRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *PDFToImagesRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *PDFToImagesRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.


### GetMetadata

`func (o *PDFToImagesRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *PDFToImagesRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *PDFToImagesRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *PDFToImagesRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *PDFToImagesRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *PDFToImagesRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *PDFToImagesRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *PDFToImagesRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetFormat

`func (o *PDFToImagesRequest) GetFormat() ImageFormat`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *PDFToImagesRequest) GetFormatOk() (*ImageFormat, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *PDFToImagesRequest) SetFormat(v ImageFormat)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *PDFToImagesRequest) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetDpi

`func (o *PDFToImagesRequest) GetDpi() int32`

GetDpi returns the Dpi field if non-nil, zero value otherwise.

### GetDpiOk

`func (o *PDFToImagesRequest) GetDpiOk() (*int32, bool)`

GetDpiOk returns a tuple with the Dpi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDpi

`func (o *PDFToImagesRequest) SetDpi(v int32)`

SetDpi sets Dpi field to given value.

### HasDpi

`func (o *PDFToImagesRequest) HasDpi() bool`

HasDpi returns a boolean if a field has been set.

### GetQuality

`func (o *PDFToImagesRequest) GetQuality() int32`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *PDFToImagesRequest) GetQualityOk() (*int32, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *PDFToImagesRequest) SetQuality(v int32)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *PDFToImagesRequest) HasQuality() bool`

HasQuality returns a boolean if a field has been set.

### GetPages

`func (o *PDFToImagesRequest) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *PDFToImagesRequest) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *PDFToImagesRequest) SetPages(v string)`

SetPages sets Pages field to given value.

### HasPages

`func (o *PDFToImagesRequest) HasPages() bool`

HasPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


