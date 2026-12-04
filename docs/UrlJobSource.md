# UrlJobSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Must be `url`. | [default to "url"]
**Url** | **string** | For a `url` input, the URL to download the file from. Removed once the job expires. | 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 

## Methods

### NewUrlJobSource

`func NewUrlJobSource(url string, ) *UrlJobSource`

NewUrlJobSource instantiates a new UrlJobSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUrlJobSourceWithDefaults

`func NewUrlJobSourceWithDefaults() *UrlJobSource`

NewUrlJobSourceWithDefaults instantiates a new UrlJobSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *UrlJobSource) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UrlJobSource) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UrlJobSource) SetType(v string)`

SetType sets Type field to given value.


### GetUrl

`func (o *UrlJobSource) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *UrlJobSource) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *UrlJobSource) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetFilename

`func (o *UrlJobSource) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *UrlJobSource) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *UrlJobSource) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *UrlJobSource) HasFilename() bool`

HasFilename returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


