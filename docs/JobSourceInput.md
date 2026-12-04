# JobSourceInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Must be `base64`. | [default to "base64"]
**Id** | **string** | The ID of the custom file, submission, combined PDF or job. | 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 
**File** | Pointer to **int32** | For a `job` input, which of its files to read (1 is the first). Default 1. | [optional] 
**CacheId** | **string** | For an `upload` input, the `fields.key` from GET /uploads/presign, once you've uploaded the file to its URL. Up to 100 MB. | 
**Url** | **string** | For a `url` input, the URL to download the file from. Removed once the job expires. | 
**Data** | **string** | For a `base64` input, the file's bytes in base64. Up to 7 MB once decoded: upload bigger files (GET /uploads/presign). A job never returns it. | 

## Methods

### NewJobSourceInput

`func NewJobSourceInput(id string, cacheId string, url string, data string, ) *JobSourceInput`

NewJobSourceInput instantiates a new JobSourceInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobSourceInputWithDefaults

`func NewJobSourceInputWithDefaults() *JobSourceInput`

NewJobSourceInputWithDefaults instantiates a new JobSourceInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *JobSourceInput) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *JobSourceInput) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *JobSourceInput) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *JobSourceInput) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *JobSourceInput) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *JobSourceInput) SetId(v string)`

SetId sets Id field to given value.


### GetFilename

`func (o *JobSourceInput) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *JobSourceInput) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *JobSourceInput) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *JobSourceInput) HasFilename() bool`

HasFilename returns a boolean if a field has been set.

### GetFile

`func (o *JobSourceInput) GetFile() int32`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *JobSourceInput) GetFileOk() (*int32, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *JobSourceInput) SetFile(v int32)`

SetFile sets File field to given value.

### HasFile

`func (o *JobSourceInput) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetCacheId

`func (o *JobSourceInput) GetCacheId() string`

GetCacheId returns the CacheId field if non-nil, zero value otherwise.

### GetCacheIdOk

`func (o *JobSourceInput) GetCacheIdOk() (*string, bool)`

GetCacheIdOk returns a tuple with the CacheId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheId

`func (o *JobSourceInput) SetCacheId(v string)`

SetCacheId sets CacheId field to given value.


### GetUrl

`func (o *JobSourceInput) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *JobSourceInput) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *JobSourceInput) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetData

`func (o *JobSourceInput) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *JobSourceInput) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *JobSourceInput) SetData(v string)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


