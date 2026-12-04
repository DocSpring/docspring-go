# JobFileJobSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Must be `job`. | [default to "job"]
**Id** | **string** | The ID of the custom file, submission, combined PDF or job. | 
**File** | Pointer to **int32** | For a `job` input, which of its files to read (1 is the first). Default 1. | [optional] 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 

## Methods

### NewJobFileJobSource

`func NewJobFileJobSource(id string, ) *JobFileJobSource`

NewJobFileJobSource instantiates a new JobFileJobSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobFileJobSourceWithDefaults

`func NewJobFileJobSourceWithDefaults() *JobFileJobSource`

NewJobFileJobSourceWithDefaults instantiates a new JobFileJobSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *JobFileJobSource) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *JobFileJobSource) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *JobFileJobSource) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *JobFileJobSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *JobFileJobSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *JobFileJobSource) SetId(v string)`

SetId sets Id field to given value.


### GetFile

`func (o *JobFileJobSource) GetFile() int32`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *JobFileJobSource) GetFileOk() (*int32, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *JobFileJobSource) SetFile(v int32)`

SetFile sets File field to given value.

### HasFile

`func (o *JobFileJobSource) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetFilename

`func (o *JobFileJobSource) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *JobFileJobSource) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *JobFileJobSource) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *JobFileJobSource) HasFilename() bool`

HasFilename returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


