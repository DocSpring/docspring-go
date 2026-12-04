# JobFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadUrl** | **string** | A temporary link to download the file. Get the job again for a new one. | 
**Filename** | **string** | The file's name, such as `contract-1.pdf` or `contract-page-3.png`. | 
**ContentType** | **string** | The file's media type, such as `application/pdf` or `image/png`. | 
**Size** | **int32** | The file's size in bytes. | 
**Sha256** | **string** | The SHA-256 hash of the file. | 
**Pages** | **[]int32** | The input's pages in this file, such as `[3]` for page 3's image or `[1, 2, 3]` for the first part of a split. Null when the file isn't made from particular pages. | 

## Methods

### NewJobFile

`func NewJobFile(downloadUrl string, filename string, contentType string, size int32, sha256 string, pages []int32, ) *JobFile`

NewJobFile instantiates a new JobFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobFileWithDefaults

`func NewJobFileWithDefaults() *JobFile`

NewJobFileWithDefaults instantiates a new JobFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadUrl

`func (o *JobFile) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *JobFile) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *JobFile) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.


### GetFilename

`func (o *JobFile) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *JobFile) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *JobFile) SetFilename(v string)`

SetFilename sets Filename field to given value.


### GetContentType

`func (o *JobFile) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *JobFile) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *JobFile) SetContentType(v string)`

SetContentType sets ContentType field to given value.


### GetSize

`func (o *JobFile) GetSize() int32`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *JobFile) GetSizeOk() (*int32, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *JobFile) SetSize(v int32)`

SetSize sets Size field to given value.


### GetSha256

`func (o *JobFile) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *JobFile) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *JobFile) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.


### GetPages

`func (o *JobFile) GetPages() []int32`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *JobFile) GetPagesOk() (*[]int32, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *JobFile) SetPages(v []int32)`

SetPages sets Pages field to given value.


### SetPagesNil

`func (o *JobFile) SetPagesNil(b bool)`

 SetPagesNil sets the value for Pages to be an explicit nil

### UnsetPages
`func (o *JobFile) UnsetPages()`

UnsetPages ensures that no value is present for Pages, not even an explicit nil

[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


