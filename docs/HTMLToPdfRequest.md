# HTMLToPdfRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | Pointer to [**JobSourceInput**](JobSourceInput.md) | The file the job reads. The job shows it as `inputs[0]`. | [optional] 
**Metadata** | Pointer to **map[string]interface{}** | Your own data about the job, such as an ID from your app. Up to 50 keys. | [optional] 
**ExpiresIn** | Pointer to **int32** | Seconds after the job finishes until its files are deleted, up to 10 years (315360000), sooner or later than the account's expiry setting. Defaults to the account's expiry setting for the PDF tools, which keeps them until you delete the job when it's off. A job that fails is kept for at least 48 hours. | [optional] 
**Html** | Pointer to **string** | The page's HTML, with its CSS in `&lt;style&gt;` elements or linked stylesheets. Up to 10 MB. The request body as a whole is limited to 10 MB too, so send a large page as a file in `input` (also up to 10 MB). | [optional] 
**Engine** | Pointer to [**JobHtmlEngine**](JobHtmlEngine.md) | What converts the page. `standard` (the default) is DocSpring's own engine: fast, and it doesn't run JavaScript. `chromium` prints the page with Chromium, which runs its JavaScript. | [optional] 
**Scale** | Pointer to **float32** | The scale Chromium prints the page at. Default 1. Only with `engine` `chromium`. | [optional] 
**HeaderHtml** | Pointer to **string** | HTML printed in each page's top margin. An element with the class `pageNumber`, `totalPages` or `date` gets the page's number, the number of pages or today's date. Give its text a `font-size`. | [optional] 
**FooterHtml** | Pointer to **string** | HTML printed in each page's bottom margin, with the same classes as `header_html`. | [optional] 
**PageSize** | Pointer to [**JobPageSize**](JobPageSize.md) | The paper size. Default `Letter`. Don't send it with `width` and `height`. | [optional] 
**Width** | Pointer to **string** | A custom page's width, such as `8.5in` or `210mm`. Send it with `height`. | [optional] 
**Height** | Pointer to **string** | A custom page's height, such as `11in` or `297mm`. Send it with `width`. | [optional] 
**Landscape** | Pointer to **bool** | Turn the page on its side. Default false. | [optional] 
**Margin** | Pointer to [**JobPageMargin**](JobPageMargin.md) | The page's margins. Each side's default is `1in`. | [optional] 
**PrintBackground** | Pointer to **bool** | Print the page's own background (what `html` or `body` sets). Default false. | [optional] 

## Methods

### NewHTMLToPdfRequest

`func NewHTMLToPdfRequest() *HTMLToPdfRequest`

NewHTMLToPdfRequest instantiates a new HTMLToPdfRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTMLToPdfRequestWithDefaults

`func NewHTMLToPdfRequestWithDefaults() *HTMLToPdfRequest`

NewHTMLToPdfRequestWithDefaults instantiates a new HTMLToPdfRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *HTMLToPdfRequest) GetInput() JobSourceInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *HTMLToPdfRequest) GetInputOk() (*JobSourceInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *HTMLToPdfRequest) SetInput(v JobSourceInput)`

SetInput sets Input field to given value.

### HasInput

`func (o *HTMLToPdfRequest) HasInput() bool`

HasInput returns a boolean if a field has been set.

### GetMetadata

`func (o *HTMLToPdfRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *HTMLToPdfRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *HTMLToPdfRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *HTMLToPdfRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetExpiresIn

`func (o *HTMLToPdfRequest) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *HTMLToPdfRequest) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *HTMLToPdfRequest) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *HTMLToPdfRequest) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.

### GetHtml

`func (o *HTMLToPdfRequest) GetHtml() string`

GetHtml returns the Html field if non-nil, zero value otherwise.

### GetHtmlOk

`func (o *HTMLToPdfRequest) GetHtmlOk() (*string, bool)`

GetHtmlOk returns a tuple with the Html field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtml

`func (o *HTMLToPdfRequest) SetHtml(v string)`

SetHtml sets Html field to given value.

### HasHtml

`func (o *HTMLToPdfRequest) HasHtml() bool`

HasHtml returns a boolean if a field has been set.

### GetEngine

`func (o *HTMLToPdfRequest) GetEngine() JobHtmlEngine`

GetEngine returns the Engine field if non-nil, zero value otherwise.

### GetEngineOk

`func (o *HTMLToPdfRequest) GetEngineOk() (*JobHtmlEngine, bool)`

GetEngineOk returns a tuple with the Engine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngine

`func (o *HTMLToPdfRequest) SetEngine(v JobHtmlEngine)`

SetEngine sets Engine field to given value.

### HasEngine

`func (o *HTMLToPdfRequest) HasEngine() bool`

HasEngine returns a boolean if a field has been set.

### GetScale

`func (o *HTMLToPdfRequest) GetScale() float32`

GetScale returns the Scale field if non-nil, zero value otherwise.

### GetScaleOk

`func (o *HTMLToPdfRequest) GetScaleOk() (*float32, bool)`

GetScaleOk returns a tuple with the Scale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScale

`func (o *HTMLToPdfRequest) SetScale(v float32)`

SetScale sets Scale field to given value.

### HasScale

`func (o *HTMLToPdfRequest) HasScale() bool`

HasScale returns a boolean if a field has been set.

### GetHeaderHtml

`func (o *HTMLToPdfRequest) GetHeaderHtml() string`

GetHeaderHtml returns the HeaderHtml field if non-nil, zero value otherwise.

### GetHeaderHtmlOk

`func (o *HTMLToPdfRequest) GetHeaderHtmlOk() (*string, bool)`

GetHeaderHtmlOk returns a tuple with the HeaderHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHtml

`func (o *HTMLToPdfRequest) SetHeaderHtml(v string)`

SetHeaderHtml sets HeaderHtml field to given value.

### HasHeaderHtml

`func (o *HTMLToPdfRequest) HasHeaderHtml() bool`

HasHeaderHtml returns a boolean if a field has been set.

### GetFooterHtml

`func (o *HTMLToPdfRequest) GetFooterHtml() string`

GetFooterHtml returns the FooterHtml field if non-nil, zero value otherwise.

### GetFooterHtmlOk

`func (o *HTMLToPdfRequest) GetFooterHtmlOk() (*string, bool)`

GetFooterHtmlOk returns a tuple with the FooterHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooterHtml

`func (o *HTMLToPdfRequest) SetFooterHtml(v string)`

SetFooterHtml sets FooterHtml field to given value.

### HasFooterHtml

`func (o *HTMLToPdfRequest) HasFooterHtml() bool`

HasFooterHtml returns a boolean if a field has been set.

### GetPageSize

`func (o *HTMLToPdfRequest) GetPageSize() JobPageSize`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *HTMLToPdfRequest) GetPageSizeOk() (*JobPageSize, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *HTMLToPdfRequest) SetPageSize(v JobPageSize)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *HTMLToPdfRequest) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetWidth

`func (o *HTMLToPdfRequest) GetWidth() string`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *HTMLToPdfRequest) GetWidthOk() (*string, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *HTMLToPdfRequest) SetWidth(v string)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *HTMLToPdfRequest) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetHeight

`func (o *HTMLToPdfRequest) GetHeight() string`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *HTMLToPdfRequest) GetHeightOk() (*string, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *HTMLToPdfRequest) SetHeight(v string)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *HTMLToPdfRequest) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetLandscape

`func (o *HTMLToPdfRequest) GetLandscape() bool`

GetLandscape returns the Landscape field if non-nil, zero value otherwise.

### GetLandscapeOk

`func (o *HTMLToPdfRequest) GetLandscapeOk() (*bool, bool)`

GetLandscapeOk returns a tuple with the Landscape field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLandscape

`func (o *HTMLToPdfRequest) SetLandscape(v bool)`

SetLandscape sets Landscape field to given value.

### HasLandscape

`func (o *HTMLToPdfRequest) HasLandscape() bool`

HasLandscape returns a boolean if a field has been set.

### GetMargin

`func (o *HTMLToPdfRequest) GetMargin() JobPageMargin`

GetMargin returns the Margin field if non-nil, zero value otherwise.

### GetMarginOk

`func (o *HTMLToPdfRequest) GetMarginOk() (*JobPageMargin, bool)`

GetMarginOk returns a tuple with the Margin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMargin

`func (o *HTMLToPdfRequest) SetMargin(v JobPageMargin)`

SetMargin sets Margin field to given value.

### HasMargin

`func (o *HTMLToPdfRequest) HasMargin() bool`

HasMargin returns a boolean if a field has been set.

### GetPrintBackground

`func (o *HTMLToPdfRequest) GetPrintBackground() bool`

GetPrintBackground returns the PrintBackground field if non-nil, zero value otherwise.

### GetPrintBackgroundOk

`func (o *HTMLToPdfRequest) GetPrintBackgroundOk() (*bool, bool)`

GetPrintBackgroundOk returns a tuple with the PrintBackground field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrintBackground

`func (o *HTMLToPdfRequest) SetPrintBackground(v bool)`

SetPrintBackground sets PrintBackground field to given value.

### HasPrintBackground

`func (o *HTMLToPdfRequest) HasPrintBackground() bool`

HasPrintBackground returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


