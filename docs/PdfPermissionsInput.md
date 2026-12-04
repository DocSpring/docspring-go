# PdfPermissionsInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Print** | Pointer to **bool** | Print the PDF. | [optional] 
**Copy** | Pointer to **bool** | Copy its text and images. | [optional] 
**Modify** | Pointer to **bool** | Change it, fill its forms and assemble its pages. | [optional] 
**Annotate** | Pointer to **bool** | Add comments and annotations. | [optional] 

## Methods

### NewPdfPermissionsInput

`func NewPdfPermissionsInput() *PdfPermissionsInput`

NewPdfPermissionsInput instantiates a new PdfPermissionsInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPdfPermissionsInputWithDefaults

`func NewPdfPermissionsInputWithDefaults() *PdfPermissionsInput`

NewPdfPermissionsInputWithDefaults instantiates a new PdfPermissionsInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrint

`func (o *PdfPermissionsInput) GetPrint() bool`

GetPrint returns the Print field if non-nil, zero value otherwise.

### GetPrintOk

`func (o *PdfPermissionsInput) GetPrintOk() (*bool, bool)`

GetPrintOk returns a tuple with the Print field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrint

`func (o *PdfPermissionsInput) SetPrint(v bool)`

SetPrint sets Print field to given value.

### HasPrint

`func (o *PdfPermissionsInput) HasPrint() bool`

HasPrint returns a boolean if a field has been set.

### GetCopy

`func (o *PdfPermissionsInput) GetCopy() bool`

GetCopy returns the Copy field if non-nil, zero value otherwise.

### GetCopyOk

`func (o *PdfPermissionsInput) GetCopyOk() (*bool, bool)`

GetCopyOk returns a tuple with the Copy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCopy

`func (o *PdfPermissionsInput) SetCopy(v bool)`

SetCopy sets Copy field to given value.

### HasCopy

`func (o *PdfPermissionsInput) HasCopy() bool`

HasCopy returns a boolean if a field has been set.

### GetModify

`func (o *PdfPermissionsInput) GetModify() bool`

GetModify returns the Modify field if non-nil, zero value otherwise.

### GetModifyOk

`func (o *PdfPermissionsInput) GetModifyOk() (*bool, bool)`

GetModifyOk returns a tuple with the Modify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModify

`func (o *PdfPermissionsInput) SetModify(v bool)`

SetModify sets Modify field to given value.

### HasModify

`func (o *PdfPermissionsInput) HasModify() bool`

HasModify returns a boolean if a field has been set.

### GetAnnotate

`func (o *PdfPermissionsInput) GetAnnotate() bool`

GetAnnotate returns the Annotate field if non-nil, zero value otherwise.

### GetAnnotateOk

`func (o *PdfPermissionsInput) GetAnnotateOk() (*bool, bool)`

GetAnnotateOk returns a tuple with the Annotate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnnotate

`func (o *PdfPermissionsInput) SetAnnotate(v bool)`

SetAnnotate sets Annotate field to given value.

### HasAnnotate

`func (o *PdfPermissionsInput) HasAnnotate() bool`

HasAnnotate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


