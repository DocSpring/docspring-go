# CustomFileJobSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Must be `custom_file`. | [default to "custom_file"]
**Id** | **string** | The ID of the custom file, submission, combined PDF or job. | 
**Filename** | Pointer to **string** | The file's name. The job names the files it makes after it (contract.pdf makes contract-1.pdf). Default the name of the custom file, job file or URL path. | [optional] 

## Methods

### NewCustomFileJobSource

`func NewCustomFileJobSource(id string, ) *CustomFileJobSource`

NewCustomFileJobSource instantiates a new CustomFileJobSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomFileJobSourceWithDefaults

`func NewCustomFileJobSourceWithDefaults() *CustomFileJobSource`

NewCustomFileJobSourceWithDefaults instantiates a new CustomFileJobSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CustomFileJobSource) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomFileJobSource) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomFileJobSource) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *CustomFileJobSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CustomFileJobSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CustomFileJobSource) SetId(v string)`

SetId sets Id field to given value.


### GetFilename

`func (o *CustomFileJobSource) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *CustomFileJobSource) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *CustomFileJobSource) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *CustomFileJobSource) HasFilename() bool`

HasFilename returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


