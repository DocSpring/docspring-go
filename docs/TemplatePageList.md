# TemplatePageList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourcePages** | **int32** | The number of pages in the template's PDF (`document.page_count`). A list made for a PDF with another page count is refused. | 
**Pages** | **[]int32** | The pages generated PDFs have, in order, each listed at most once: `1` to `source_pages` are the PDF's pages, and the numbers after them are the `blank_pages`, in that list's order. A page left out is deleted. | 
**BlankPages** | [**[]TemplateBlankPage**](TemplateBlankPage.md) | The blank pages added to the template, each numbered in `pages` after the PDF's pages. Blank pages left out of `pages` are deleted, and keep their fields. | 

## Methods

### NewTemplatePageList

`func NewTemplatePageList(sourcePages int32, pages []int32, blankPages []TemplateBlankPage, ) *TemplatePageList`

NewTemplatePageList instantiates a new TemplatePageList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplatePageListWithDefaults

`func NewTemplatePageListWithDefaults() *TemplatePageList`

NewTemplatePageListWithDefaults instantiates a new TemplatePageList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourcePages

`func (o *TemplatePageList) GetSourcePages() int32`

GetSourcePages returns the SourcePages field if non-nil, zero value otherwise.

### GetSourcePagesOk

`func (o *TemplatePageList) GetSourcePagesOk() (*int32, bool)`

GetSourcePagesOk returns a tuple with the SourcePages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePages

`func (o *TemplatePageList) SetSourcePages(v int32)`

SetSourcePages sets SourcePages field to given value.


### GetPages

`func (o *TemplatePageList) GetPages() []int32`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *TemplatePageList) GetPagesOk() (*[]int32, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *TemplatePageList) SetPages(v []int32)`

SetPages sets Pages field to given value.


### GetBlankPages

`func (o *TemplatePageList) GetBlankPages() []TemplateBlankPage`

GetBlankPages returns the BlankPages field if non-nil, zero value otherwise.

### GetBlankPagesOk

`func (o *TemplatePageList) GetBlankPagesOk() (*[]TemplateBlankPage, bool)`

GetBlankPagesOk returns a tuple with the BlankPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlankPages

`func (o *TemplatePageList) SetBlankPages(v []TemplateBlankPage)`

SetBlankPages sets BlankPages field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


