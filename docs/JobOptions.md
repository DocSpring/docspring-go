# JobOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pages** | Pointer to **string** | The pages the tool used, such as `1-3,5,8-z`. | [optional] 
**PagesPerFile** | Pointer to **int32** | split_pdf's pages per file. | [optional] 
**Ranges** | Pointer to **[]string** | split_pdf's ranges, one per file. | [optional] 
**Angle** | Pointer to **float32** | rotate_pages' turn in degrees clockwise, or watermark_pdf's angle in degrees anticlockwise. | [optional] 
**Permissions** | Pointer to [**PdfPermissions**](PdfPermissions.md) | encrypt_pdf's permissions. | [optional] 
**Text** | Pointer to **string** | watermark_pdf's text, or add_page_numbers' label. | [optional] 
**FontSize** | Pointer to **float32** | The text's size in points. | [optional] 
**Color** | Pointer to **string** | watermark_pdf's text color. | [optional] 
**Opacity** | Pointer to **float32** | watermark_pdf's opacity. | [optional] 
**Layer** | Pointer to **string** | Whether watermark_pdf put its text `over` or `under` the page content. | [optional] 
**Position** | Pointer to **string** | Where add_page_numbers put the numbers, such as `bottom_center`. | [optional] 
**StartAt** | Pointer to **int32** | add_page_numbers' first number. | [optional] 
**Format** | Pointer to **string** | pdf_to_images' image format, `png` or `jpg`. | [optional] 
**Dpi** | Pointer to **int32** | pdf_to_images' resolution in dots per inch. | [optional] 
**Quality** | Pointer to **int32** | pdf_to_images' JPEG quality. | [optional] 
**PageSize** | Pointer to **string** | images_to_pdf's page size, or html_to_pdf's and markdown_to_pdf's paper size. | [optional] 
**Width** | Pointer to **string** | html_to_pdf's and markdown_to_pdf's custom page width. | [optional] 
**Height** | Pointer to **string** | html_to_pdf's and markdown_to_pdf's custom page height. | [optional] 
**Landscape** | Pointer to **bool** | Whether html_to_pdf or markdown_to_pdf turned the page on its side. | [optional] 
**Margin** | Pointer to **map[string]interface{}** | html_to_pdf's and markdown_to_pdf's page margins (`top`, `right`, `bottom`, `left`). | [optional] 
**PrintBackground** | Pointer to **bool** | Whether html_to_pdf or markdown_to_pdf printed the page's own background. | [optional] 
**Engine** | Pointer to **string** | The engine an html_to_pdf job asked for, `standard` or `chromium`. | [optional] 
**Scale** | Pointer to **float32** | html_to_pdf's scale on Chromium. | [optional] 

## Methods

### NewJobOptions

`func NewJobOptions() *JobOptions`

NewJobOptions instantiates a new JobOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobOptionsWithDefaults

`func NewJobOptionsWithDefaults() *JobOptions`

NewJobOptionsWithDefaults instantiates a new JobOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPages

`func (o *JobOptions) GetPages() string`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *JobOptions) GetPagesOk() (*string, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *JobOptions) SetPages(v string)`

SetPages sets Pages field to given value.

### HasPages

`func (o *JobOptions) HasPages() bool`

HasPages returns a boolean if a field has been set.

### GetPagesPerFile

`func (o *JobOptions) GetPagesPerFile() int32`

GetPagesPerFile returns the PagesPerFile field if non-nil, zero value otherwise.

### GetPagesPerFileOk

`func (o *JobOptions) GetPagesPerFileOk() (*int32, bool)`

GetPagesPerFileOk returns a tuple with the PagesPerFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagesPerFile

`func (o *JobOptions) SetPagesPerFile(v int32)`

SetPagesPerFile sets PagesPerFile field to given value.

### HasPagesPerFile

`func (o *JobOptions) HasPagesPerFile() bool`

HasPagesPerFile returns a boolean if a field has been set.

### GetRanges

`func (o *JobOptions) GetRanges() []string`

GetRanges returns the Ranges field if non-nil, zero value otherwise.

### GetRangesOk

`func (o *JobOptions) GetRangesOk() (*[]string, bool)`

GetRangesOk returns a tuple with the Ranges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRanges

`func (o *JobOptions) SetRanges(v []string)`

SetRanges sets Ranges field to given value.

### HasRanges

`func (o *JobOptions) HasRanges() bool`

HasRanges returns a boolean if a field has been set.

### GetAngle

`func (o *JobOptions) GetAngle() float32`

GetAngle returns the Angle field if non-nil, zero value otherwise.

### GetAngleOk

`func (o *JobOptions) GetAngleOk() (*float32, bool)`

GetAngleOk returns a tuple with the Angle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAngle

`func (o *JobOptions) SetAngle(v float32)`

SetAngle sets Angle field to given value.

### HasAngle

`func (o *JobOptions) HasAngle() bool`

HasAngle returns a boolean if a field has been set.

### GetPermissions

`func (o *JobOptions) GetPermissions() PdfPermissions`

GetPermissions returns the Permissions field if non-nil, zero value otherwise.

### GetPermissionsOk

`func (o *JobOptions) GetPermissionsOk() (*PdfPermissions, bool)`

GetPermissionsOk returns a tuple with the Permissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissions

`func (o *JobOptions) SetPermissions(v PdfPermissions)`

SetPermissions sets Permissions field to given value.

### HasPermissions

`func (o *JobOptions) HasPermissions() bool`

HasPermissions returns a boolean if a field has been set.

### GetText

`func (o *JobOptions) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *JobOptions) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *JobOptions) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *JobOptions) HasText() bool`

HasText returns a boolean if a field has been set.

### GetFontSize

`func (o *JobOptions) GetFontSize() float32`

GetFontSize returns the FontSize field if non-nil, zero value otherwise.

### GetFontSizeOk

`func (o *JobOptions) GetFontSizeOk() (*float32, bool)`

GetFontSizeOk returns a tuple with the FontSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFontSize

`func (o *JobOptions) SetFontSize(v float32)`

SetFontSize sets FontSize field to given value.

### HasFontSize

`func (o *JobOptions) HasFontSize() bool`

HasFontSize returns a boolean if a field has been set.

### GetColor

`func (o *JobOptions) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *JobOptions) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *JobOptions) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *JobOptions) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetOpacity

`func (o *JobOptions) GetOpacity() float32`

GetOpacity returns the Opacity field if non-nil, zero value otherwise.

### GetOpacityOk

`func (o *JobOptions) GetOpacityOk() (*float32, bool)`

GetOpacityOk returns a tuple with the Opacity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpacity

`func (o *JobOptions) SetOpacity(v float32)`

SetOpacity sets Opacity field to given value.

### HasOpacity

`func (o *JobOptions) HasOpacity() bool`

HasOpacity returns a boolean if a field has been set.

### GetLayer

`func (o *JobOptions) GetLayer() string`

GetLayer returns the Layer field if non-nil, zero value otherwise.

### GetLayerOk

`func (o *JobOptions) GetLayerOk() (*string, bool)`

GetLayerOk returns a tuple with the Layer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayer

`func (o *JobOptions) SetLayer(v string)`

SetLayer sets Layer field to given value.

### HasLayer

`func (o *JobOptions) HasLayer() bool`

HasLayer returns a boolean if a field has been set.

### GetPosition

`func (o *JobOptions) GetPosition() string`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *JobOptions) GetPositionOk() (*string, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *JobOptions) SetPosition(v string)`

SetPosition sets Position field to given value.

### HasPosition

`func (o *JobOptions) HasPosition() bool`

HasPosition returns a boolean if a field has been set.

### GetStartAt

`func (o *JobOptions) GetStartAt() int32`

GetStartAt returns the StartAt field if non-nil, zero value otherwise.

### GetStartAtOk

`func (o *JobOptions) GetStartAtOk() (*int32, bool)`

GetStartAtOk returns a tuple with the StartAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartAt

`func (o *JobOptions) SetStartAt(v int32)`

SetStartAt sets StartAt field to given value.

### HasStartAt

`func (o *JobOptions) HasStartAt() bool`

HasStartAt returns a boolean if a field has been set.

### GetFormat

`func (o *JobOptions) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *JobOptions) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *JobOptions) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *JobOptions) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetDpi

`func (o *JobOptions) GetDpi() int32`

GetDpi returns the Dpi field if non-nil, zero value otherwise.

### GetDpiOk

`func (o *JobOptions) GetDpiOk() (*int32, bool)`

GetDpiOk returns a tuple with the Dpi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDpi

`func (o *JobOptions) SetDpi(v int32)`

SetDpi sets Dpi field to given value.

### HasDpi

`func (o *JobOptions) HasDpi() bool`

HasDpi returns a boolean if a field has been set.

### GetQuality

`func (o *JobOptions) GetQuality() int32`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *JobOptions) GetQualityOk() (*int32, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *JobOptions) SetQuality(v int32)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *JobOptions) HasQuality() bool`

HasQuality returns a boolean if a field has been set.

### GetPageSize

`func (o *JobOptions) GetPageSize() string`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *JobOptions) GetPageSizeOk() (*string, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *JobOptions) SetPageSize(v string)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *JobOptions) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetWidth

`func (o *JobOptions) GetWidth() string`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *JobOptions) GetWidthOk() (*string, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *JobOptions) SetWidth(v string)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *JobOptions) HasWidth() bool`

HasWidth returns a boolean if a field has been set.

### GetHeight

`func (o *JobOptions) GetHeight() string`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *JobOptions) GetHeightOk() (*string, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *JobOptions) SetHeight(v string)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *JobOptions) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetLandscape

`func (o *JobOptions) GetLandscape() bool`

GetLandscape returns the Landscape field if non-nil, zero value otherwise.

### GetLandscapeOk

`func (o *JobOptions) GetLandscapeOk() (*bool, bool)`

GetLandscapeOk returns a tuple with the Landscape field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLandscape

`func (o *JobOptions) SetLandscape(v bool)`

SetLandscape sets Landscape field to given value.

### HasLandscape

`func (o *JobOptions) HasLandscape() bool`

HasLandscape returns a boolean if a field has been set.

### GetMargin

`func (o *JobOptions) GetMargin() map[string]interface{}`

GetMargin returns the Margin field if non-nil, zero value otherwise.

### GetMarginOk

`func (o *JobOptions) GetMarginOk() (*map[string]interface{}, bool)`

GetMarginOk returns a tuple with the Margin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMargin

`func (o *JobOptions) SetMargin(v map[string]interface{})`

SetMargin sets Margin field to given value.

### HasMargin

`func (o *JobOptions) HasMargin() bool`

HasMargin returns a boolean if a field has been set.

### GetPrintBackground

`func (o *JobOptions) GetPrintBackground() bool`

GetPrintBackground returns the PrintBackground field if non-nil, zero value otherwise.

### GetPrintBackgroundOk

`func (o *JobOptions) GetPrintBackgroundOk() (*bool, bool)`

GetPrintBackgroundOk returns a tuple with the PrintBackground field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrintBackground

`func (o *JobOptions) SetPrintBackground(v bool)`

SetPrintBackground sets PrintBackground field to given value.

### HasPrintBackground

`func (o *JobOptions) HasPrintBackground() bool`

HasPrintBackground returns a boolean if a field has been set.

### GetEngine

`func (o *JobOptions) GetEngine() string`

GetEngine returns the Engine field if non-nil, zero value otherwise.

### GetEngineOk

`func (o *JobOptions) GetEngineOk() (*string, bool)`

GetEngineOk returns a tuple with the Engine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngine

`func (o *JobOptions) SetEngine(v string)`

SetEngine sets Engine field to given value.

### HasEngine

`func (o *JobOptions) HasEngine() bool`

HasEngine returns a boolean if a field has been set.

### GetScale

`func (o *JobOptions) GetScale() float32`

GetScale returns the Scale field if non-nil, zero value otherwise.

### GetScaleOk

`func (o *JobOptions) GetScaleOk() (*float32, bool)`

GetScaleOk returns a tuple with the Scale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScale

`func (o *JobOptions) SetScale(v float32)`

SetScale sets Scale field to given value.

### HasScale

`func (o *JobOptions) HasScale() bool`

HasScale returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


