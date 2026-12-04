# Base64JobSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Must be `base64`. | [default to "base64"]
**Data** | **string** | For a `base64` input, the file's bytes in base64. Up to 7 MB once decoded: upload bigger files (GET /uploads/presign). A job never returns it. | 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 

## Methods

### NewBase64JobSource

`func NewBase64JobSource(data string, ) *Base64JobSource`

NewBase64JobSource instantiates a new Base64JobSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBase64JobSourceWithDefaults

`func NewBase64JobSourceWithDefaults() *Base64JobSource`

NewBase64JobSourceWithDefaults instantiates a new Base64JobSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *Base64JobSource) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Base64JobSource) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Base64JobSource) SetType(v string)`

SetType sets Type field to given value.


### GetData

`func (o *Base64JobSource) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *Base64JobSource) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *Base64JobSource) SetData(v string)`

SetData sets Data field to given value.


### GetFilename

`func (o *Base64JobSource) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *Base64JobSource) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *Base64JobSource) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *Base64JobSource) HasFilename() bool`

HasFilename returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


