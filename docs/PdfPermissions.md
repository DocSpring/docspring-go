# PdfPermissions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Print** | Pointer to **bool** | Print the PDF. | [optional] 
**Copy** | Pointer to **bool** | Copy its text and images. | [optional] 
**Modify** | Pointer to **bool** | Change it, fill its forms and assemble its pages. | [optional] 
**Annotate** | Pointer to **bool** | Add comments and annotations. | [optional] 

## Methods

### NewPdfPermissions

`func NewPdfPermissions() *PdfPermissions`

NewPdfPermissions instantiates a new PdfPermissions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPdfPermissionsWithDefaults

`func NewPdfPermissionsWithDefaults() *PdfPermissions`

NewPdfPermissionsWithDefaults instantiates a new PdfPermissions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrint

`func (o *PdfPermissions) GetPrint() bool`

GetPrint returns the Print field if non-nil, zero value otherwise.

### GetPrintOk

`func (o *PdfPermissions) GetPrintOk() (*bool, bool)`

GetPrintOk returns a tuple with the Print field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrint

`func (o *PdfPermissions) SetPrint(v bool)`

SetPrint sets Print field to given value.

### HasPrint

`func (o *PdfPermissions) HasPrint() bool`

HasPrint returns a boolean if a field has been set.

### GetCopy

`func (o *PdfPermissions) GetCopy() bool`

GetCopy returns the Copy field if non-nil, zero value otherwise.

### GetCopyOk

`func (o *PdfPermissions) GetCopyOk() (*bool, bool)`

GetCopyOk returns a tuple with the Copy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCopy

`func (o *PdfPermissions) SetCopy(v bool)`

SetCopy sets Copy field to given value.

### HasCopy

`func (o *PdfPermissions) HasCopy() bool`

HasCopy returns a boolean if a field has been set.

### GetModify

`func (o *PdfPermissions) GetModify() bool`

GetModify returns the Modify field if non-nil, zero value otherwise.

### GetModifyOk

`func (o *PdfPermissions) GetModifyOk() (*bool, bool)`

GetModifyOk returns a tuple with the Modify field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModify

`func (o *PdfPermissions) SetModify(v bool)`

SetModify sets Modify field to given value.

### HasModify

`func (o *PdfPermissions) HasModify() bool`

HasModify returns a boolean if a field has been set.

### GetAnnotate

`func (o *PdfPermissions) GetAnnotate() bool`

GetAnnotate returns the Annotate field if non-nil, zero value otherwise.

### GetAnnotateOk

`func (o *PdfPermissions) GetAnnotateOk() (*bool, bool)`

GetAnnotateOk returns a tuple with the Annotate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnnotate

`func (o *PdfPermissions) SetAnnotate(v bool)`

SetAnnotate sets Annotate field to given value.

### HasAnnotate

`func (o *PdfPermissions) HasAnnotate() bool`

HasAnnotate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


