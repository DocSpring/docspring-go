# ImagesToPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inputs** | [**[]JobSourceInput**](JobSourceInput.md) | The files the job reads, in order. Empty for an html_to_pdf or markdown_to_pdf job whose request sent the document itself. | 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**PageSize** | Pointer to [**PageSize**](PageSize.md) | Each page's size: `fit` (the default) makes each page the size of its image. A paper size centers each image on a page of that size, landscape for an image wider than it is tall, and shrinks an image only when it's larger than the page. | [optional] 

## Methods

### NewImagesToPdfRequest

`func NewImagesToPdfRequest(inputs []JobSourceInput, ) *ImagesToPdfRequest`

NewImagesToPdfRequest instantiates a new ImagesToPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewImagesToPdfRequestWithDefaults

`func NewImagesToPdfRequestWithDefaults() *ImagesToPdfRequest`

NewImagesToPdfRequestWithDefaults instantiates a new ImagesToPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputs

`func (o *ImagesToPdfRequest) GetInputs() []JobSourceInput`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ImagesToPdfRequest) GetInputsOk() (*[]JobSourceInput, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ImagesToPdfRequest) SetInputs(v []JobSourceInput)`

SetInputs sets Inputs field to given value.


### GetMetadata

`func (o *ImagesToPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ImagesToPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ImagesToPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ImagesToPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *ImagesToPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *ImagesToPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *ImagesToPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *ImagesToPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetPageSize

`func (o *ImagesToPdfRequest) GetPageSize() PageSize`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *ImagesToPdfRequest) GetPageSizeOk() (*PageSize, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *ImagesToPdfRequest) SetPageSize(v PageSize)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *ImagesToPdfRequest) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


