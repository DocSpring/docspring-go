# JobSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**JobSourceType**](JobSourceType.md) | Where the file comes from: a custom file (POST /custom_files), a submission's or combined PDF's PDF, a file another job made, a file you uploaded (GET /uploads/presign), a URL to download, or the file itself in `data`. | 
**Id** | Pointer to **string** | The ID of the custom file, submission, combined PDF or job. | [optional] 
**File** | Pointer to **int32** | For a `job` input, which of its files to read (1 is the first). Default 1. | [optional] 
**CacheId** | Pointer to **string** | For an `upload` input, the `fields.key` from GET /uploads/presign, once you've uploaded the file to its URL. Up to 100 MB. | [optional] 
**Url** | Pointer to **string** | For a `url` input, the URL to download the file from. Removed once the job expires. | [optional] 
**Data** | Pointer to **string** | For a `base64` input, the file's bytes in base64. Up to 7 MB once decoded: upload bigger files (GET /uploads/presign). A job never returns it. | [optional] 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 

## Methods

### NewJobSource

`func NewJobSource(type_ JobSourceType, ) *JobSource`

NewJobSource instantiates a new JobSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobSourceWithDefaults

`func NewJobSourceWithDefaults() *JobSource`

NewJobSourceWithDefaults instantiates a new JobSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *JobSource) GetType() JobSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *JobSource) GetTypeOk() (*JobSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *JobSource) SetType(v JobSourceType)`

SetType sets Type field to given value.


### GetId

`func (o *JobSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *JobSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *JobSource) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *JobSource) HasId() bool`

HasId returns a boolean if a field has been set.

### GetFile

`func (o *JobSource) GetFile() int32`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *JobSource) GetFileOk() (*int32, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *JobSource) SetFile(v int32)`

SetFile sets File field to given value.

### HasFile

`func (o *JobSource) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetCacheId

`func (o *JobSource) GetCacheId() string`

GetCacheId returns the CacheId field if non-nil, zero value otherwise.

### GetCacheIdOk

`func (o *JobSource) GetCacheIdOk() (*string, bool)`

GetCacheIdOk returns a tuple with the CacheId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheId

`func (o *JobSource) SetCacheId(v string)`

SetCacheId sets CacheId field to given value.

### HasCacheId

`func (o *JobSource) HasCacheId() bool`

HasCacheId returns a boolean if a field has been set.

### GetUrl

`func (o *JobSource) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *JobSource) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *JobSource) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *JobSource) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetData

`func (o *JobSource) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *JobSource) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *JobSource) SetData(v string)`

SetData sets Data field to given value.

### HasData

`func (o *JobSource) HasData() bool`

HasData returns a boolean if a field has been set.

### GetFilename

`func (o *JobSource) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *JobSource) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *JobSource) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *JobSource) HasFilename() bool`

HasFilename returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


