# MarkdownToPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | Pointer to [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | [optional] 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**HeaderHtml** | Pointer to **string** | HTML printed in each page's top margin. An element with the class `pageNumber`, `totalPages` or `date` gets the page's number, the number of pages or today's date. Give its text a `font-size`. | [optional] 
**FooterHtml** | Pointer to **string** | HTML printed in each page's bottom margin, with the same classes as `header_html`. | [optional] 
**PageSize** | Pointer to [**JobPageSize**](JobPageSize.md) | The paper size. Default `Letter`. Don't send it with `width` and `height`. | [optional] 
**Width** | Pointer to **string** | A custom page's width, such as `8.5in` or `210mm`. Send it with `height`. | [optional] 
**Height** | Pointer to **string** | A custom page's height, such as `11in` or `297mm`. Send it with `width`. | [optional] 
**Landscape** | Pointer to **bool** | Turn the page on its side. Default false. | [optional] 
**Margin** | Pointer to [**JobPageMargin**](JobPageMargin.md) | The page's margins. Each side's default is `1in`. | [optional] 
**PrintBackground** | Pointer to **bool** | Print the page's own background (what `html` or `body` sets). Default false. | [optional] 
**Markdown** | Pointer to **string** | The Markdown. Up to 10 MB. The request body as a whole is limited to 10 MB too, so send a large document as a file in `input` (also up to 10 MB). | [optional] 
**Css** | Pointer to **string** | CSS added after DocSpring's stylesheet for Markdown, so its rules win: `h1 { font-family: Georgia, serif; }` changes the headings' font. | [optional] 

## Methods

### NewMarkdownToPdfRequest

`func NewMarkdownToPdfRequest() *MarkdownToPdfRequest`

NewMarkdownToPdfRequest instantiates a new MarkdownToPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMarkdownToPdfRequestWithDefaults

`func NewMarkdownToPdfRequestWithDefaults() *MarkdownToPdfRequest`

NewMarkdownToPdfRequestWithDefaults instantiates a new MarkdownToPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *MarkdownToPdfRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *MarkdownToPdfRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *MarkdownToPdfRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.

### HasInput

`func (o *MarkdownToPdfRequest) HasInput() bool`

HasInput returns a boolean if a field has been set.

### GetMetadata

`func (o *MarkdownToPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MarkdownToPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MarkdownToPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *MarkdownToPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *MarkdownToPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *MarkdownToPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *MarkdownToPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *MarkdownToPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetHeaderHtml

`func (o *MarkdownToPdfRequest) GetHeaderHtml() string`

GetHeaderHtml returns the HeaderHtml field if non-nil, zero value otherwise.

### GetHeaderHtmlOk

`func (o *MarkdownToPdfRequest) GetHeaderHtmlOk() (*string, bool)`

GetHeaderHtmlOk returns a tuple with the HeaderHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHtml

`func (o *MarkdownToPdfRequest) SetHeaderHtml(v string)`

SetHeaderHtml sets HeaderHtml field to given value.

### HasHeaderHtml

`func (o *MarkdownToPdfRequest) HasHeaderHtml() bool`

HasHeaderHtml returns a boolean if a field has been set.

### GetFooterHtml

`func (o *MarkdownToPdfRequest) GetFooterHtml() string`

GetFooterHtml returns the FooterHtml field if non-nil, zero value otherwise.

### GetFooterHtmlOk

`func (o *MarkdownToPdfRequest) GetFooterHtmlOk() (*string, bool)`

GetFooterHtmlOk returns a tuple with the FooterHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooterHtml

`func (o *MarkdownToPdfRequest) SetFooterHtml(v string)`

SetFooterHtml sets FooterHtml field to given value.

### HasFooterHtml

`func (o *MarkdownToPdfRequest) HasFooterHtml() bool`

HasFooterHtml returns a boolean if a field has been set.

### GetPageSize

`func (o *MarkdownToPdfRequest) GetPageSize() JobPageSize`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *MarkdownToPdfRequest) GetPageSizeOk() (*JobPageSize, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *MarkdownToPdfRequest) SetPageSize(v JobPageSize)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *MarkdownToPdfRequest) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetWidth

`func (o *MarkdownToPdfRequest) GetWidth() string`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *MarkdownToPdfRequest) GetWidthOk() (*string, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *MarkdownToPdfRequest) SetWidth(v string)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *MarkdownToPdfRequest) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetHeight

`func (o *MarkdownToPdfRequest) GetHeight() string`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *MarkdownToPdfRequest) GetHeightOk() (*string, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *MarkdownToPdfRequest) SetHeight(v string)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *MarkdownToPdfRequest) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetLandscape

`func (o *MarkdownToPdfRequest) GetLandscape() bool`

GetLandscape returns the Landscape field if non-nil, zero value otherwise.

### GetLandscapeOk

`func (o *MarkdownToPdfRequest) GetLandscapeOk() (*bool, bool)`

GetLandscapeOk returns a tuple with the Landscape field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLandscape

`func (o *MarkdownToPdfRequest) SetLandscape(v bool)`

SetLandscape sets Landscape field to given value.

### HasLandscape

`func (o *MarkdownToPdfRequest) HasLandscape() bool`

HasLandscape returns a boolean if a field has been set.

### GetMargin

`func (o *MarkdownToPdfRequest) GetMargin() JobPageMargin`

GetMargin returns the Margin field if non-nil, zero value otherwise.

### GetMarginOk

`func (o *MarkdownToPdfRequest) GetMarginOk() (*JobPageMargin, bool)`

GetMarginOk returns a tuple with the Margin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMargin

`func (o *MarkdownToPdfRequest) SetMargin(v JobPageMargin)`

SetMargin sets Margin field to given value.

### HasMargin

`func (o *MarkdownToPdfRequest) HasMargin() bool`

HasMargin returns a boolean if a field has been set.

### GetPrintBackground

`func (o *MarkdownToPdfRequest) GetPrintBackground() bool`

GetPrintBackground returns the PrintBackground field if non-nil, zero value otherwise.

### GetPrintBackgroundOk

`func (o *MarkdownToPdfRequest) GetPrintBackgroundOk() (*bool, bool)`

GetPrintBackgroundOk returns a tuple with the PrintBackground field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrintBackground

`func (o *MarkdownToPdfRequest) SetPrintBackground(v bool)`

SetPrintBackground sets PrintBackground field to given value.

### HasPrintBackground

`func (o *MarkdownToPdfRequest) HasPrintBackground() bool`

HasPrintBackground returns a boolean if a field has been set.

### GetMarkdown

`func (o *MarkdownToPdfRequest) GetMarkdown() string`

GetMarkdown returns the Markdown field if non-nil, zero value otherwise.

### GetMarkdownOk

`func (o *MarkdownToPdfRequest) GetMarkdownOk() (*string, bool)`

GetMarkdownOk returns a tuple with the Markdown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkdown

`func (o *MarkdownToPdfRequest) SetMarkdown(v string)`

SetMarkdown sets Markdown field to given value.

### HasMarkdown

`func (o *MarkdownToPdfRequest) HasMarkdown() bool`

HasMarkdown returns a boolean if a field has been set.

### GetCss

`func (o *MarkdownToPdfRequest) GetCss() string`

GetCss returns the Css field if non-nil, zero value otherwise.

### GetCssOk

`func (o *MarkdownToPdfRequest) GetCssOk() (*string, bool)`

GetCssOk returns a tuple with the Css field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCss

`func (o *MarkdownToPdfRequest) SetCss(v string)`

SetCss sets Css field to given value.

### HasCss

`func (o *MarkdownToPdfRequest) HasCss() bool`

HasCss returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


