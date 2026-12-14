# UpdateTemplateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The template's name. | [optional] 
**Description** | Pointer to **NullableString** | Shown under the template's name at the top of its hosted forms, and used as their meta description. Not shown on embedded forms or signature requests. | [optional] 
**OutputFormat** | Pointer to [**OutputFormat**](OutputFormat.md) | What each submission makes unless its request sets `output_formats`: `docx` (a Word document), `odt` (an OpenDocument file, converted from the Word document) or `pdf`. A Word template's is chosen when it's created; other templates always make PDFs. A Word template that encrypts its PDFs makes PDFs, because Word documents and OpenDocument files can't be password-protected. | [optional] 
**ParentFolderId** | Pointer to **NullableString** | The ID of the folder the template is in. Null for a template at the root. Setting it moves the template and all of its published versions. | [optional] 
**Locked** | Pointer to **bool** | A locked template can't be changed or deleted until it's unlocked (`locked` can always be changed). | [optional] 
**PageList** | Pointer to [**NullableTemplatePageListInput**](TemplatePageListInput.md) | A PDF template's pages in the order its generated PDFs have them, when they've been reordered or deleted, or blank pages added (the Pages tab in the template editor). Null when generated PDFs have the PDF's pages in order, and for other templates. Setting it to null puts the PDF's pages back in order and removes the blank pages. Replacing the PDF resets it. Fields stay on their pages: a deleted page's fields are kept, and left out of the template's fields, its schema and generated PDFs until the page is back. A blank page with fields can be deleted (left out of `pages`), but not removed from `blank_pages`. | [optional] 
**AddSignatureRequestSubmissionIdFooters** | Pointer to **bool** | Print the submission ID in the footer of each page of PDFs signed through signature requests. | [optional] 
**AiFieldNamingLanguage** | Pointer to [**AiFieldNamingLanguage**](AiFieldNamingLanguage.md) | The language AI field setup names fields in: `auto` uses the form's language when it's written in the Latin alphabet without accents, and English otherwise; `english` always uses English; `form_language` uses the form's language and script. New templates take it from your account's template settings. Null for HTML templates. | [optional] 
**AllowAdditionalProperties** | Pointer to **bool** | Accept submission data with properties that aren't fields of the template. | [optional] 
**AllowSkippingOptionalFields** | Pointer to **bool** | Visual Forms JS 2.16.0 to 2.23.0 only: with it on, Continue takes the place of Next once the required fields are filled in. Later versions use `continue_before_optional_fields`. | [optional] 
**ContinueBeforeOptionalFields** | Pointer to **bool** | Visual forms and signature request forms show the Continue button next to Next as soon as the required fields are filled in, without visiting each optional field. Turned off, Continue shows in place of Next only once every field has a value or has been visited. The `allowSkippingOptionalFields` embed option overrides it. | [optional] 
**DefaultFormMode** | Pointer to [**TemplateFormMode**](TemplateFormMode.md) | The hosted form that /templates/{template_id}/form shows when its URL has no `mode` parameter: `web` (the web form), `visual` (the visual form, where fields are filled in on the PDF) or `dual` (both, in tabs). Only PDF templates have a visual form, so other templates accept only `web`. | [optional] 
**EditableSubmissions** | Pointer to **bool** | Generate PDFs whose text and check fields stay fillable, with an empty signature field where a signature or initials field has no signature ("Generate Editable PDFs"). A submission's `editable` overrides it. | [optional] 
**EmbedDomains** | Pointer to **[]string** | The sites that can embed the template's live signature requests, its embedded template editor and its visual form: a host such as `app.example.com`, with an optional leading wildcard (`*.example.com`), port (`localhost:3000`) or scheme (`https://app.example.com`; without one, `http` and `https` both work), without a path. Each one is stored in lowercase, without a trailing slash. Browsers open a live signature request in a frame only on these sites (and DocSpring's), so with an empty list it can't be embedded anywhere; a test signature request can be embedded on any site. The embedded template editor loads only for a page on one of these sites (by its Referer or Origin header), and on any site when the list is empty. A visual form embedded with Visual Forms JS loads only on these sites, and on any site when the list is empty. Web Forms JS isn't restricted. | [optional] 
**EmbedEditAllowSettings** | Pointer to **bool** | Allow the embedded template editor to change sensitive template settings (webhooks, redirect URL, encryption, public access, expiration and so on). | [optional] 
**EmbedEditAllowVersioning** | Pointer to **bool** | Allow the embedded template editor to publish, restore, compare and delete published versions. | [optional] 
**EmbedEditAllowDocumentReplacement** | Pointer to **bool** | Allow the embedded template editor to replace the template's PDF. | [optional] 
**EncryptPdfs** | Pointer to **bool** | Encrypt generated PDFs with `encrypt_pdfs_password`. A Word template can only encrypt its PDFs when its `output_format` is `pdf`, because Word documents and OpenDocument files can't be password-protected. | [optional] 
**EncryptPdfsPassword** | Pointer to **NullableString** | The password that opens encrypted PDFs. It's never returned; `has_encrypt_pdfs_password` says if it's set. | [optional] 
**ExpireSubmissions** | Pointer to **bool** | Delete each submission's data and files after `expire_after` `expiration_interval`, when `override_account_expiry` is on. | [optional] 
**ExpireAfter** | Pointer to **int32** | How many `expiration_interval`s a submission's data and PDF are kept for, when `expire_submissions` and `override_account_expiry` are on. At most 5256000 (10 years in minutes). | [optional] 
**ExpirationInterval** | Pointer to [**ExpirationInterval**](ExpirationInterval.md) | The unit of `expire_after`. | [optional] 
**MergeAuditTrailPdf** | Pointer to **bool** | Add the audit trail to the end of PDFs signed through signature requests. | [optional] 
**ParseDatesUsingTemplateDateFormat** | Pointer to **bool** | Date fields also accept NN/NN/YYYY dates (with slashes, dashes or dots), read in the order of the template's default date format: month first for %m/%d/%Y, day first for %d/%m/%Y. When false, date fields only accept YYYY-MM-DD. Applies to PDF templates: an HTML or Word template's date fields only accept YYYY-MM-DD. Date fields that include a time take RFC 3339 date-times either way. | [optional] 
**PublicSubmissions** | Pointer to **bool** | Allow anyone with a submission's ID to download its PDF. | [optional] 
**PublicWebForm** | Pointer to **bool** | Allow anyone to fill in the template's web form. | [optional] 
**RedirectUrl** | Pointer to **NullableString** | Where the web form sends people after they submit it, instead of showing its success screen. After its `?` or `#`, it can have variables such as `{{ data.first_name }}`, which the form fills in with what they submitted. | [optional] 
**SignatureRequestDisclosureUrl** | Pointer to **NullableString** | Your own electronic records and signatures disclosure: the page that "I agree to use electronic records and signatures" links to on the signing form, where you tell signers how to get a paper copy and how to withdraw their consent. Null links to DocSpring's disclosure. The audit trail records the page each signer was shown. | [optional] 
**SignatureRequestEmailAttachments** | Pointer to [**NullableSignatureRequestEmailAttachments**](SignatureRequestEmailAttachments.md) | How DocSpring's completed emails send the signed PDF to your signers and CCs: `attachment` (attached, or a download link when it's too big to attach) or `link` (a download link). Null uses your account's rule: a link if your account has signed a BAA, otherwise attached. A signature request uses the value it had when the request was created. | [optional] 
**SignatureRequestFromAddress** | Pointer to **NullableString** | The address DocSpring's emails to your signers come from: an address at one of your verified email domains, on the Growth plan or higher. Null sends them from DocSpring's shared address, with "via DocSpring" after the sender name. | [optional] 
**SignatureRequestIncludeSigningToken** | Pointer to **bool** | Puts a signing token in `signature_request_signing_url`, as `{{ token_id }}` and `{{ token_secret }}`, so your page can open the signing form without creating a token itself. The email then carries a credential: anyone who has it can open the form and sign. | [optional] 
**SignatureRequestFromName** | Pointer to **NullableString** | The sender name on the emails DocSpring sends your signers, as in "Acme via DocSpring". It can't contain an email address, a website or quotes. Null uses your account's name. | [optional] 
**SignatureRequestNotificationEmails** | Pointer to **[]string** | Who DocSpring tells when a signature request's document is completed or declined, or an email bounces or can't be sent: members of your DocSpring team or addresses at your verified email domains. Empty means your account's owner. A submission's `notification_emails` replaces them. | [optional] 
**SignatureRequestReplyTo** | Pointer to **NullableString** | Where your signers' replies to DocSpring's emails go: a member of your DocSpring team or an address at one of your verified email domains. Null means your account's owner. A submission's `reply_to` replaces it. | [optional] 
**SignatureRequestSigningUrl** | Pointer to **NullableString** | A page on your own site that the button in DocSpring's email to a signer opens, instead of DocSpring's signing page: an https URL on one of your verified email domains or a subdomain of one, on the Growth plan or higher. It must include `{{ signature_request_id }}`. Your page authenticates the signer, creates a token for the signature request, and opens the signing form with it. Null links to DocSpring's signing page. | [optional] 
**SuccessTitle** | Pointer to **NullableString** | The title of the web form's success screen. When it's null or empty, the screen says "Thanks for filling out" and the template's name. It can have variables such as `{{ data.first_name }}`. | [optional] 
**SuccessMessage** | Pointer to **NullableString** | A message under the title of the web form's success screen, as plain text. Line breaks show, and web addresses become links. It can have variables such as `{{ data.first_name }}`. | [optional] 
**ShowFillAgainButton** | Pointer to **bool** | Whether the web form's success screen has a "Fill out again" button, which clears the form so someone can fill it in again. | [optional] 
**FormSectionsInOrder** | Pointer to **bool** | Whether a web form with sections makes people fill them out in order. When true, a later section stays locked until they reach it with Next. When false, they can open any section from the list, and Next and Submit still check their answers. | [optional] 
**Defaults** | Pointer to [**TemplateDefaultsInput**](TemplateDefaultsInput.md) | The default style of the template's fields. Setting it replaces the whole object. | [optional] 
**FieldDependencies** | Pointer to [**[]TemplateFieldDependencyInput**](TemplateFieldDependencyInput.md) | The template's conditional logic rules. Setting them replaces all of the rules. | [optional] 
**FieldGroups** | Pointer to [**[]FieldGroupInput**](FieldGroupInput.md) | Changes to the settings of the template's field groups, each with the `name` of the group it changes. Settings left out keep their values, and groups left out are unchanged. | [optional] 
**FormSections** | Pointer to [**[]TemplateFormSectionInput**](TemplateFormSectionInput.md) | The web form's sections, in order. Setting them replaces all of the sections; an empty list removes them. | [optional] 
**SignerRoles** | Pointer to [**[]TemplateSignerRoleInput**](TemplateSignerRoleInput.md) | The template's signer roles, in order. Setting them replaces the whole list: a role left out is deleted, and its fields are left unassigned. Give each role you keep its `id`. | [optional] 
**SignatureRequestCc** | Pointer to **[]string** | Who gets a copy of the completed document when DocSpring emails a submission's signers, with the submission's `cc`: email addresses, or `{{ variables }}` that name an address in the submission's data, such as `{{ agent.email }}`. A value the data doesn't have prints nothing, and an address that comes out blank is left out. The data has to have the value, so it's one of the template's fields (one the sender fills in) or the template allows additional properties: setting a variable that isn't a field is a `422` otherwise. They don't sign. Setting it replaces the whole list. | [optional] 
**PredefinedFields** | Pointer to [**[]PredefinedFieldInput**](PredefinedFieldInput.md) | The field names that people using the embedded template editor choose from, each with the data type and settings a field gets when it's given that name. Setting it replaces the whole list; an empty list turns them off. | [optional] 
**PredefinedFieldsSampleData** | Pointer to **map[string]interface{}** | Sample submission data that sets `predefined_fields`: each value becomes a predefined field, with a type that fits it (`string`, `number`, `boolean`, `date`, `email` or `url`) and `required_in_template` true. Nested objects and arrays become names with `/`, such as `customer/email`. Without `predefined_fields` in the same request, it replaces them; with them, it adds to them and sets the types of the ones it has values for. | [optional] 
**Html** | Pointer to **NullableString** | The HTML of an HTML template, as a Liquid template. Null for other templates. | [optional] 
**Scss** | Pointer to **NullableString** | The SCSS of an HTML template. | [optional] 
**HeaderHtml** | Pointer to **NullableString** | The HTML printed at the top of each page of an HTML template. | [optional] 
**FooterHtml** | Pointer to **NullableString** | The HTML printed at the bottom of each page of an HTML template. | [optional] 
**HtmlEngineOptions** | Pointer to [**NullableHtmlEngineOptionsInput**](HtmlEngineOptionsInput.md) | Null resets the options to their defaults. | [optional] 
**HtmlEscapeData** | Pointer to **bool** | Whether an HTML template HTML-escapes the values it prints. When true, `{{ value }}` prints a value as text, so a `&lt;` or `&amp;` in it is printed as that character, and `{{ value | raw }}` prints a value as HTML. New HTML templates default to true. Templates created before October 2026, or with API v1 (except Markdown templates), default to false, which prints every value as HTML. Null for other templates. | [optional] 
**Markdown** | Pointer to **bool** | Whether an HTML template's `html` is Markdown: GitHub Flavored Markdown, which can also hold HTML. DocSpring renders its Liquid, then converts it to HTML, and values it prints are never read as Markdown. The header and footer HTML stay HTML. A Markdown template created without `scss` gets DocSpring's Markdown stylesheet. Defaults to false. Null for other templates. | [optional] 
**HtmlEngine** | Pointer to [**TemplateHTMLEngine**](TemplateHTMLEngine.md) | What renders an HTML template's PDFs: `standard` (DocSpring's own renderer, much faster, and its previews follow your changes in the template editor) or `chromium` (headless Chrome, for JavaScript and the CSS that `standard` doesn't support). New HTML templates use your account's default for new templates of their kind, Markdown or not (`standard` unless your account chose `chromium`). Null for other templates. | [optional] 
**Layout** | Pointer to **map[string]interface{}** | A page design's layout: its page setup, its sections and the elements placed in them, in the Page Designer layout format (https://docspring.com/docs/page-designer/layout-format/). Its JSON Schema is at https://docspring.com/schemas/page-designer/layout.v1.json. Null for other templates. Setting it replaces the whole layout, and DocSpring adds a field for each value it reads. Left out when a page design is created, it starts with an empty page. | [optional] 
**OverrideAccountExpiry** | Pointer to **bool** | Whether the template's own expiry (`expire_submissions`, `expire_after` and `expiration_interval`) decides when all its submissions are deleted, with or without signature requests, including keeping them until you delete them. When false, the account's expiry settings do. Turning `expire_submissions` on also turns this on, unless the same request sets it, and so does creating a template with `expire_submissions` on or off. | [optional] 
**SingleUse** | Pointer to **bool** | Whether the template is a document sent for signature once. A single-use template isn't in the list of templates and doesn't count toward the plan's templates, and it makes one live signature request (test requests are unlimited). A live submission without signature requests is refused. Set it to false to save the document as a template, which is refused when the plan has no room for another template. A template can't be made single-use after it's created. | [optional] 
**SyncFields** | Pointer to **bool** | Add a field for each value the template's code or layout reads for the first time, with a type worked out from how it's used. Existing fields keep their settings, and a field you deleted while the code still read the value stays deleted. Default true. Set it to false to manage the fields yourself with the fields endpoints: a form field whose field isn't on the template then fails its submissions and previews. Only for HTML templates and page designs: a Word template takes it with its document, in PUT /templates/{template_id}/document or PUT /templates/{template_id}/document/upload. | [optional] 

## Methods

### NewUpdateTemplateRequest

`func NewUpdateTemplateRequest() *UpdateTemplateRequest`

NewUpdateTemplateRequest instantiates a new UpdateTemplateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateTemplateRequestWithDefaults

`func NewUpdateTemplateRequestWithDefaults() *UpdateTemplateRequest`

NewUpdateTemplateRequestWithDefaults instantiates a new UpdateTemplateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *UpdateTemplateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateTemplateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateTemplateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateTemplateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *UpdateTemplateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateTemplateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateTemplateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateTemplateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *UpdateTemplateRequest) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *UpdateTemplateRequest) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetOutputFormat

`func (o *UpdateTemplateRequest) GetOutputFormat() OutputFormat`

GetOutputFormat returns the OutputFormat field if non-nil, zero value otherwise.

### GetOutputFormatOk

`func (o *UpdateTemplateRequest) GetOutputFormatOk() (*OutputFormat, bool)`

GetOutputFormatOk returns a tuple with the OutputFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputFormat

`func (o *UpdateTemplateRequest) SetOutputFormat(v OutputFormat)`

SetOutputFormat sets OutputFormat field to given value.

### HasOutputFormat

`func (o *UpdateTemplateRequest) HasOutputFormat() bool`

HasOutputFormat returns a boolean if a field has been set.

### GetParentFolderId

`func (o *UpdateTemplateRequest) GetParentFolderId() string`

GetParentFolderId returns the ParentFolderId field if non-nil, zero value otherwise.

### GetParentFolderIdOk

`func (o *UpdateTemplateRequest) GetParentFolderIdOk() (*string, bool)`

GetParentFolderIdOk returns a tuple with the ParentFolderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentFolderId

`func (o *UpdateTemplateRequest) SetParentFolderId(v string)`

SetParentFolderId sets ParentFolderId field to given value.

### HasParentFolderId

`func (o *UpdateTemplateRequest) HasParentFolderId() bool`

HasParentFolderId returns a boolean if a field has been set.

### SetParentFolderIdNil

`func (o *UpdateTemplateRequest) SetParentFolderIdNil(b bool)`

 SetParentFolderIdNil sets the value for ParentFolderId to be an explicit nil

### UnsetParentFolderId
`func (o *UpdateTemplateRequest) UnsetParentFolderId()`

UnsetParentFolderId ensures that no value is present for ParentFolderId, not even an explicit nil
### GetLocked

`func (o *UpdateTemplateRequest) GetLocked() bool`

GetLocked returns the Locked field if non-nil, zero value otherwise.

### GetLockedOk

`func (o *UpdateTemplateRequest) GetLockedOk() (*bool, bool)`

GetLockedOk returns a tuple with the Locked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocked

`func (o *UpdateTemplateRequest) SetLocked(v bool)`

SetLocked sets Locked field to given value.

### HasLocked

`func (o *UpdateTemplateRequest) HasLocked() bool`

HasLocked returns a boolean if a field has been set.

### GetPageList

`func (o *UpdateTemplateRequest) GetPageList() TemplatePageListInput`

GetPageList returns the PageList field if non-nil, zero value otherwise.

### GetPageListOk

`func (o *UpdateTemplateRequest) GetPageListOk() (*TemplatePageListInput, bool)`

GetPageListOk returns a tuple with the PageList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageList

`func (o *UpdateTemplateRequest) SetPageList(v TemplatePageListInput)`

SetPageList sets PageList field to given value.

### HasPageList

`func (o *UpdateTemplateRequest) HasPageList() bool`

HasPageList returns a boolean if a field has been set.

### SetPageListNil

`func (o *UpdateTemplateRequest) SetPageListNil(b bool)`

 SetPageListNil sets the value for PageList to be an explicit nil

### UnsetPageList
`func (o *UpdateTemplateRequest) UnsetPageList()`

UnsetPageList ensures that no value is present for PageList, not even an explicit nil
### GetAddSignatureRequestSubmissionIdFooters

`func (o *UpdateTemplateRequest) GetAddSignatureRequestSubmissionIdFooters() bool`

GetAddSignatureRequestSubmissionIdFooters returns the AddSignatureRequestSubmissionIdFooters field if non-nil, zero value otherwise.

### GetAddSignatureRequestSubmissionIdFootersOk

`func (o *UpdateTemplateRequest) GetAddSignatureRequestSubmissionIdFootersOk() (*bool, bool)`

GetAddSignatureRequestSubmissionIdFootersOk returns a tuple with the AddSignatureRequestSubmissionIdFooters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddSignatureRequestSubmissionIdFooters

`func (o *UpdateTemplateRequest) SetAddSignatureRequestSubmissionIdFooters(v bool)`

SetAddSignatureRequestSubmissionIdFooters sets AddSignatureRequestSubmissionIdFooters field to given value.

### HasAddSignatureRequestSubmissionIdFooters

`func (o *UpdateTemplateRequest) HasAddSignatureRequestSubmissionIdFooters() bool`

HasAddSignatureRequestSubmissionIdFooters returns a boolean if a field has been set.

### GetAiFieldNamingLanguage

`func (o *UpdateTemplateRequest) GetAiFieldNamingLanguage() AiFieldNamingLanguage`

GetAiFieldNamingLanguage returns the AiFieldNamingLanguage field if non-nil, zero value otherwise.

### GetAiFieldNamingLanguageOk

`func (o *UpdateTemplateRequest) GetAiFieldNamingLanguageOk() (*AiFieldNamingLanguage, bool)`

GetAiFieldNamingLanguageOk returns a tuple with the AiFieldNamingLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiFieldNamingLanguage

`func (o *UpdateTemplateRequest) SetAiFieldNamingLanguage(v AiFieldNamingLanguage)`

SetAiFieldNamingLanguage sets AiFieldNamingLanguage field to given value.

### HasAiFieldNamingLanguage

`func (o *UpdateTemplateRequest) HasAiFieldNamingLanguage() bool`

HasAiFieldNamingLanguage returns a boolean if a field has been set.

### GetAllowAdditionalProperties

`func (o *UpdateTemplateRequest) GetAllowAdditionalProperties() bool`

GetAllowAdditionalProperties returns the AllowAdditionalProperties field if non-nil, zero value otherwise.

### GetAllowAdditionalPropertiesOk

`func (o *UpdateTemplateRequest) GetAllowAdditionalPropertiesOk() (*bool, bool)`

GetAllowAdditionalPropertiesOk returns a tuple with the AllowAdditionalProperties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowAdditionalProperties

`func (o *UpdateTemplateRequest) SetAllowAdditionalProperties(v bool)`

SetAllowAdditionalProperties sets AllowAdditionalProperties field to given value.

### HasAllowAdditionalProperties

`func (o *UpdateTemplateRequest) HasAllowAdditionalProperties() bool`

HasAllowAdditionalProperties returns a boolean if a field has been set.

### GetAllowSkippingOptionalFields

`func (o *UpdateTemplateRequest) GetAllowSkippingOptionalFields() bool`

GetAllowSkippingOptionalFields returns the AllowSkippingOptionalFields field if non-nil, zero value otherwise.

### GetAllowSkippingOptionalFieldsOk

`func (o *UpdateTemplateRequest) GetAllowSkippingOptionalFieldsOk() (*bool, bool)`

GetAllowSkippingOptionalFieldsOk returns a tuple with the AllowSkippingOptionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSkippingOptionalFields

`func (o *UpdateTemplateRequest) SetAllowSkippingOptionalFields(v bool)`

SetAllowSkippingOptionalFields sets AllowSkippingOptionalFields field to given value.

### HasAllowSkippingOptionalFields

`func (o *UpdateTemplateRequest) HasAllowSkippingOptionalFields() bool`

HasAllowSkippingOptionalFields returns a boolean if a field has been set.

### GetContinueBeforeOptionalFields

`func (o *UpdateTemplateRequest) GetContinueBeforeOptionalFields() bool`

GetContinueBeforeOptionalFields returns the ContinueBeforeOptionalFields field if non-nil, zero value otherwise.

### GetContinueBeforeOptionalFieldsOk

`func (o *UpdateTemplateRequest) GetContinueBeforeOptionalFieldsOk() (*bool, bool)`

GetContinueBeforeOptionalFieldsOk returns a tuple with the ContinueBeforeOptionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContinueBeforeOptionalFields

`func (o *UpdateTemplateRequest) SetContinueBeforeOptionalFields(v bool)`

SetContinueBeforeOptionalFields sets ContinueBeforeOptionalFields field to given value.

### HasContinueBeforeOptionalFields

`func (o *UpdateTemplateRequest) HasContinueBeforeOptionalFields() bool`

HasContinueBeforeOptionalFields returns a boolean if a field has been set.

### GetDefaultFormMode

`func (o *UpdateTemplateRequest) GetDefaultFormMode() TemplateFormMode`

GetDefaultFormMode returns the DefaultFormMode field if non-nil, zero value otherwise.

### GetDefaultFormModeOk

`func (o *UpdateTemplateRequest) GetDefaultFormModeOk() (*TemplateFormMode, bool)`

GetDefaultFormModeOk returns a tuple with the DefaultFormMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFormMode

`func (o *UpdateTemplateRequest) SetDefaultFormMode(v TemplateFormMode)`

SetDefaultFormMode sets DefaultFormMode field to given value.

### HasDefaultFormMode

`func (o *UpdateTemplateRequest) HasDefaultFormMode() bool`

HasDefaultFormMode returns a boolean if a field has been set.

### GetEditableSubmissions

`func (o *UpdateTemplateRequest) GetEditableSubmissions() bool`

GetEditableSubmissions returns the EditableSubmissions field if non-nil, zero value otherwise.

### GetEditableSubmissionsOk

`func (o *UpdateTemplateRequest) GetEditableSubmissionsOk() (*bool, bool)`

GetEditableSubmissionsOk returns a tuple with the EditableSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditableSubmissions

`func (o *UpdateTemplateRequest) SetEditableSubmissions(v bool)`

SetEditableSubmissions sets EditableSubmissions field to given value.

### HasEditableSubmissions

`func (o *UpdateTemplateRequest) HasEditableSubmissions() bool`

HasEditableSubmissions returns a boolean if a field has been set.

### GetEmbedDomains

`func (o *UpdateTemplateRequest) GetEmbedDomains() []string`

GetEmbedDomains returns the EmbedDomains field if non-nil, zero value otherwise.

### GetEmbedDomainsOk

`func (o *UpdateTemplateRequest) GetEmbedDomainsOk() (*[]string, bool)`

GetEmbedDomainsOk returns a tuple with the EmbedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedDomains

`func (o *UpdateTemplateRequest) SetEmbedDomains(v []string)`

SetEmbedDomains sets EmbedDomains field to given value.

### HasEmbedDomains

`func (o *UpdateTemplateRequest) HasEmbedDomains() bool`

HasEmbedDomains returns a boolean if a field has been set.

### GetEmbedEditAllowSettings

`func (o *UpdateTemplateRequest) GetEmbedEditAllowSettings() bool`

GetEmbedEditAllowSettings returns the EmbedEditAllowSettings field if non-nil, zero value otherwise.

### GetEmbedEditAllowSettingsOk

`func (o *UpdateTemplateRequest) GetEmbedEditAllowSettingsOk() (*bool, bool)`

GetEmbedEditAllowSettingsOk returns a tuple with the EmbedEditAllowSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowSettings

`func (o *UpdateTemplateRequest) SetEmbedEditAllowSettings(v bool)`

SetEmbedEditAllowSettings sets EmbedEditAllowSettings field to given value.

### HasEmbedEditAllowSettings

`func (o *UpdateTemplateRequest) HasEmbedEditAllowSettings() bool`

HasEmbedEditAllowSettings returns a boolean if a field has been set.

### GetEmbedEditAllowVersioning

`func (o *UpdateTemplateRequest) GetEmbedEditAllowVersioning() bool`

GetEmbedEditAllowVersioning returns the EmbedEditAllowVersioning field if non-nil, zero value otherwise.

### GetEmbedEditAllowVersioningOk

`func (o *UpdateTemplateRequest) GetEmbedEditAllowVersioningOk() (*bool, bool)`

GetEmbedEditAllowVersioningOk returns a tuple with the EmbedEditAllowVersioning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowVersioning

`func (o *UpdateTemplateRequest) SetEmbedEditAllowVersioning(v bool)`

SetEmbedEditAllowVersioning sets EmbedEditAllowVersioning field to given value.

### HasEmbedEditAllowVersioning

`func (o *UpdateTemplateRequest) HasEmbedEditAllowVersioning() bool`

HasEmbedEditAllowVersioning returns a boolean if a field has been set.

### GetEmbedEditAllowDocumentReplacement

`func (o *UpdateTemplateRequest) GetEmbedEditAllowDocumentReplacement() bool`

GetEmbedEditAllowDocumentReplacement returns the EmbedEditAllowDocumentReplacement field if non-nil, zero value otherwise.

### GetEmbedEditAllowDocumentReplacementOk

`func (o *UpdateTemplateRequest) GetEmbedEditAllowDocumentReplacementOk() (*bool, bool)`

GetEmbedEditAllowDocumentReplacementOk returns a tuple with the EmbedEditAllowDocumentReplacement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowDocumentReplacement

`func (o *UpdateTemplateRequest) SetEmbedEditAllowDocumentReplacement(v bool)`

SetEmbedEditAllowDocumentReplacement sets EmbedEditAllowDocumentReplacement field to given value.

### HasEmbedEditAllowDocumentReplacement

`func (o *UpdateTemplateRequest) HasEmbedEditAllowDocumentReplacement() bool`

HasEmbedEditAllowDocumentReplacement returns a boolean if a field has been set.

### GetEncryptPdfs

`func (o *UpdateTemplateRequest) GetEncryptPdfs() bool`

GetEncryptPdfs returns the EncryptPdfs field if non-nil, zero value otherwise.

### GetEncryptPdfsOk

`func (o *UpdateTemplateRequest) GetEncryptPdfsOk() (*bool, bool)`

GetEncryptPdfsOk returns a tuple with the EncryptPdfs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptPdfs

`func (o *UpdateTemplateRequest) SetEncryptPdfs(v bool)`

SetEncryptPdfs sets EncryptPdfs field to given value.

### HasEncryptPdfs

`func (o *UpdateTemplateRequest) HasEncryptPdfs() bool`

HasEncryptPdfs returns a boolean if a field has been set.

### GetEncryptPdfsPassword

`func (o *UpdateTemplateRequest) GetEncryptPdfsPassword() string`

GetEncryptPdfsPassword returns the EncryptPdfsPassword field if non-nil, zero value otherwise.

### GetEncryptPdfsPasswordOk

`func (o *UpdateTemplateRequest) GetEncryptPdfsPasswordOk() (*string, bool)`

GetEncryptPdfsPasswordOk returns a tuple with the EncryptPdfsPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptPdfsPassword

`func (o *UpdateTemplateRequest) SetEncryptPdfsPassword(v string)`

SetEncryptPdfsPassword sets EncryptPdfsPassword field to given value.

### HasEncryptPdfsPassword

`func (o *UpdateTemplateRequest) HasEncryptPdfsPassword() bool`

HasEncryptPdfsPassword returns a boolean if a field has been set.

### SetEncryptPdfsPasswordNil

`func (o *UpdateTemplateRequest) SetEncryptPdfsPasswordNil(b bool)`

 SetEncryptPdfsPasswordNil sets the value for EncryptPdfsPassword to be an explicit nil

### UnsetEncryptPdfsPassword
`func (o *UpdateTemplateRequest) UnsetEncryptPdfsPassword()`

UnsetEncryptPdfsPassword ensures that no value is present for EncryptPdfsPassword, not even an explicit nil
### GetExpireSubmissions

`func (o *UpdateTemplateRequest) GetExpireSubmissions() bool`

GetExpireSubmissions returns the ExpireSubmissions field if non-nil, zero value otherwise.

### GetExpireSubmissionsOk

`func (o *UpdateTemplateRequest) GetExpireSubmissionsOk() (*bool, bool)`

GetExpireSubmissionsOk returns a tuple with the ExpireSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireSubmissions

`func (o *UpdateTemplateRequest) SetExpireSubmissions(v bool)`

SetExpireSubmissions sets ExpireSubmissions field to given value.

### HasExpireSubmissions

`func (o *UpdateTemplateRequest) HasExpireSubmissions() bool`

HasExpireSubmissions returns a boolean if a field has been set.

### GetExpireAfter

`func (o *UpdateTemplateRequest) GetExpireAfter() int32`

GetExpireAfter returns the ExpireAfter field if non-nil, zero value otherwise.

### GetExpireAfterOk

`func (o *UpdateTemplateRequest) GetExpireAfterOk() (*int32, bool)`

GetExpireAfterOk returns a tuple with the ExpireAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireAfter

`func (o *UpdateTemplateRequest) SetExpireAfter(v int32)`

SetExpireAfter sets ExpireAfter field to given value.

### HasExpireAfter

`func (o *UpdateTemplateRequest) HasExpireAfter() bool`

HasExpireAfter returns a boolean if a field has been set.

### GetExpirationInterval

`func (o *UpdateTemplateRequest) GetExpirationInterval() ExpirationInterval`

GetExpirationInterval returns the ExpirationInterval field if non-nil, zero value otherwise.

### GetExpirationIntervalOk

`func (o *UpdateTemplateRequest) GetExpirationIntervalOk() (*ExpirationInterval, bool)`

GetExpirationIntervalOk returns a tuple with the ExpirationInterval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationInterval

`func (o *UpdateTemplateRequest) SetExpirationInterval(v ExpirationInterval)`

SetExpirationInterval sets ExpirationInterval field to given value.

### HasExpirationInterval

`func (o *UpdateTemplateRequest) HasExpirationInterval() bool`

HasExpirationInterval returns a boolean if a field has been set.

### GetMergeAuditTrailPdf

`func (o *UpdateTemplateRequest) GetMergeAuditTrailPdf() bool`

GetMergeAuditTrailPdf returns the MergeAuditTrailPdf field if non-nil, zero value otherwise.

### GetMergeAuditTrailPdfOk

`func (o *UpdateTemplateRequest) GetMergeAuditTrailPdfOk() (*bool, bool)`

GetMergeAuditTrailPdfOk returns a tuple with the MergeAuditTrailPdf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMergeAuditTrailPdf

`func (o *UpdateTemplateRequest) SetMergeAuditTrailPdf(v bool)`

SetMergeAuditTrailPdf sets MergeAuditTrailPdf field to given value.

### HasMergeAuditTrailPdf

`func (o *UpdateTemplateRequest) HasMergeAuditTrailPdf() bool`

HasMergeAuditTrailPdf returns a boolean if a field has been set.

### GetParseDatesUsingTemplateDateFormat

`func (o *UpdateTemplateRequest) GetParseDatesUsingTemplateDateFormat() bool`

GetParseDatesUsingTemplateDateFormat returns the ParseDatesUsingTemplateDateFormat field if non-nil, zero value otherwise.

### GetParseDatesUsingTemplateDateFormatOk

`func (o *UpdateTemplateRequest) GetParseDatesUsingTemplateDateFormatOk() (*bool, bool)`

GetParseDatesUsingTemplateDateFormatOk returns a tuple with the ParseDatesUsingTemplateDateFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParseDatesUsingTemplateDateFormat

`func (o *UpdateTemplateRequest) SetParseDatesUsingTemplateDateFormat(v bool)`

SetParseDatesUsingTemplateDateFormat sets ParseDatesUsingTemplateDateFormat field to given value.

### HasParseDatesUsingTemplateDateFormat

`func (o *UpdateTemplateRequest) HasParseDatesUsingTemplateDateFormat() bool`

HasParseDatesUsingTemplateDateFormat returns a boolean if a field has been set.

### GetPublicSubmissions

`func (o *UpdateTemplateRequest) GetPublicSubmissions() bool`

GetPublicSubmissions returns the PublicSubmissions field if non-nil, zero value otherwise.

### GetPublicSubmissionsOk

`func (o *UpdateTemplateRequest) GetPublicSubmissionsOk() (*bool, bool)`

GetPublicSubmissionsOk returns a tuple with the PublicSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicSubmissions

`func (o *UpdateTemplateRequest) SetPublicSubmissions(v bool)`

SetPublicSubmissions sets PublicSubmissions field to given value.

### HasPublicSubmissions

`func (o *UpdateTemplateRequest) HasPublicSubmissions() bool`

HasPublicSubmissions returns a boolean if a field has been set.

### GetPublicWebForm

`func (o *UpdateTemplateRequest) GetPublicWebForm() bool`

GetPublicWebForm returns the PublicWebForm field if non-nil, zero value otherwise.

### GetPublicWebFormOk

`func (o *UpdateTemplateRequest) GetPublicWebFormOk() (*bool, bool)`

GetPublicWebFormOk returns a tuple with the PublicWebForm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicWebForm

`func (o *UpdateTemplateRequest) SetPublicWebForm(v bool)`

SetPublicWebForm sets PublicWebForm field to given value.

### HasPublicWebForm

`func (o *UpdateTemplateRequest) HasPublicWebForm() bool`

HasPublicWebForm returns a boolean if a field has been set.

### GetRedirectUrl

`func (o *UpdateTemplateRequest) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *UpdateTemplateRequest) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *UpdateTemplateRequest) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.

### HasRedirectUrl

`func (o *UpdateTemplateRequest) HasRedirectUrl() bool`

HasRedirectUrl returns a boolean if a field has been set.

### SetRedirectUrlNil

`func (o *UpdateTemplateRequest) SetRedirectUrlNil(b bool)`

 SetRedirectUrlNil sets the value for RedirectUrl to be an explicit nil

### UnsetRedirectUrl
`func (o *UpdateTemplateRequest) UnsetRedirectUrl()`

UnsetRedirectUrl ensures that no value is present for RedirectUrl, not even an explicit nil
### GetSignatureRequestDisclosureUrl

`func (o *UpdateTemplateRequest) GetSignatureRequestDisclosureUrl() string`

GetSignatureRequestDisclosureUrl returns the SignatureRequestDisclosureUrl field if non-nil, zero value otherwise.

### GetSignatureRequestDisclosureUrlOk

`func (o *UpdateTemplateRequest) GetSignatureRequestDisclosureUrlOk() (*string, bool)`

GetSignatureRequestDisclosureUrlOk returns a tuple with the SignatureRequestDisclosureUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestDisclosureUrl

`func (o *UpdateTemplateRequest) SetSignatureRequestDisclosureUrl(v string)`

SetSignatureRequestDisclosureUrl sets SignatureRequestDisclosureUrl field to given value.

### HasSignatureRequestDisclosureUrl

`func (o *UpdateTemplateRequest) HasSignatureRequestDisclosureUrl() bool`

HasSignatureRequestDisclosureUrl returns a boolean if a field has been set.

### SetSignatureRequestDisclosureUrlNil

`func (o *UpdateTemplateRequest) SetSignatureRequestDisclosureUrlNil(b bool)`

 SetSignatureRequestDisclosureUrlNil sets the value for SignatureRequestDisclosureUrl to be an explicit nil

### UnsetSignatureRequestDisclosureUrl
`func (o *UpdateTemplateRequest) UnsetSignatureRequestDisclosureUrl()`

UnsetSignatureRequestDisclosureUrl ensures that no value is present for SignatureRequestDisclosureUrl, not even an explicit nil
### GetSignatureRequestEmailAttachments

`func (o *UpdateTemplateRequest) GetSignatureRequestEmailAttachments() SignatureRequestEmailAttachments`

GetSignatureRequestEmailAttachments returns the SignatureRequestEmailAttachments field if non-nil, zero value otherwise.

### GetSignatureRequestEmailAttachmentsOk

`func (o *UpdateTemplateRequest) GetSignatureRequestEmailAttachmentsOk() (*SignatureRequestEmailAttachments, bool)`

GetSignatureRequestEmailAttachmentsOk returns a tuple with the SignatureRequestEmailAttachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestEmailAttachments

`func (o *UpdateTemplateRequest) SetSignatureRequestEmailAttachments(v SignatureRequestEmailAttachments)`

SetSignatureRequestEmailAttachments sets SignatureRequestEmailAttachments field to given value.

### HasSignatureRequestEmailAttachments

`func (o *UpdateTemplateRequest) HasSignatureRequestEmailAttachments() bool`

HasSignatureRequestEmailAttachments returns a boolean if a field has been set.

### SetSignatureRequestEmailAttachmentsNil

`func (o *UpdateTemplateRequest) SetSignatureRequestEmailAttachmentsNil(b bool)`

 SetSignatureRequestEmailAttachmentsNil sets the value for SignatureRequestEmailAttachments to be an explicit nil

### UnsetSignatureRequestEmailAttachments
`func (o *UpdateTemplateRequest) UnsetSignatureRequestEmailAttachments()`

UnsetSignatureRequestEmailAttachments ensures that no value is present for SignatureRequestEmailAttachments, not even an explicit nil
### GetSignatureRequestFromAddress

`func (o *UpdateTemplateRequest) GetSignatureRequestFromAddress() string`

GetSignatureRequestFromAddress returns the SignatureRequestFromAddress field if non-nil, zero value otherwise.

### GetSignatureRequestFromAddressOk

`func (o *UpdateTemplateRequest) GetSignatureRequestFromAddressOk() (*string, bool)`

GetSignatureRequestFromAddressOk returns a tuple with the SignatureRequestFromAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestFromAddress

`func (o *UpdateTemplateRequest) SetSignatureRequestFromAddress(v string)`

SetSignatureRequestFromAddress sets SignatureRequestFromAddress field to given value.

### HasSignatureRequestFromAddress

`func (o *UpdateTemplateRequest) HasSignatureRequestFromAddress() bool`

HasSignatureRequestFromAddress returns a boolean if a field has been set.

### SetSignatureRequestFromAddressNil

`func (o *UpdateTemplateRequest) SetSignatureRequestFromAddressNil(b bool)`

 SetSignatureRequestFromAddressNil sets the value for SignatureRequestFromAddress to be an explicit nil

### UnsetSignatureRequestFromAddress
`func (o *UpdateTemplateRequest) UnsetSignatureRequestFromAddress()`

UnsetSignatureRequestFromAddress ensures that no value is present for SignatureRequestFromAddress, not even an explicit nil
### GetSignatureRequestIncludeSigningToken

`func (o *UpdateTemplateRequest) GetSignatureRequestIncludeSigningToken() bool`

GetSignatureRequestIncludeSigningToken returns the SignatureRequestIncludeSigningToken field if non-nil, zero value otherwise.

### GetSignatureRequestIncludeSigningTokenOk

`func (o *UpdateTemplateRequest) GetSignatureRequestIncludeSigningTokenOk() (*bool, bool)`

GetSignatureRequestIncludeSigningTokenOk returns a tuple with the SignatureRequestIncludeSigningToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestIncludeSigningToken

`func (o *UpdateTemplateRequest) SetSignatureRequestIncludeSigningToken(v bool)`

SetSignatureRequestIncludeSigningToken sets SignatureRequestIncludeSigningToken field to given value.

### HasSignatureRequestIncludeSigningToken

`func (o *UpdateTemplateRequest) HasSignatureRequestIncludeSigningToken() bool`

HasSignatureRequestIncludeSigningToken returns a boolean if a field has been set.

### GetSignatureRequestFromName

`func (o *UpdateTemplateRequest) GetSignatureRequestFromName() string`

GetSignatureRequestFromName returns the SignatureRequestFromName field if non-nil, zero value otherwise.

### GetSignatureRequestFromNameOk

`func (o *UpdateTemplateRequest) GetSignatureRequestFromNameOk() (*string, bool)`

GetSignatureRequestFromNameOk returns a tuple with the SignatureRequestFromName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestFromName

`func (o *UpdateTemplateRequest) SetSignatureRequestFromName(v string)`

SetSignatureRequestFromName sets SignatureRequestFromName field to given value.

### HasSignatureRequestFromName

`func (o *UpdateTemplateRequest) HasSignatureRequestFromName() bool`

HasSignatureRequestFromName returns a boolean if a field has been set.

### SetSignatureRequestFromNameNil

`func (o *UpdateTemplateRequest) SetSignatureRequestFromNameNil(b bool)`

 SetSignatureRequestFromNameNil sets the value for SignatureRequestFromName to be an explicit nil

### UnsetSignatureRequestFromName
`func (o *UpdateTemplateRequest) UnsetSignatureRequestFromName()`

UnsetSignatureRequestFromName ensures that no value is present for SignatureRequestFromName, not even an explicit nil
### GetSignatureRequestNotificationEmails

`func (o *UpdateTemplateRequest) GetSignatureRequestNotificationEmails() []string`

GetSignatureRequestNotificationEmails returns the SignatureRequestNotificationEmails field if non-nil, zero value otherwise.

### GetSignatureRequestNotificationEmailsOk

`func (o *UpdateTemplateRequest) GetSignatureRequestNotificationEmailsOk() (*[]string, bool)`

GetSignatureRequestNotificationEmailsOk returns a tuple with the SignatureRequestNotificationEmails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestNotificationEmails

`func (o *UpdateTemplateRequest) SetSignatureRequestNotificationEmails(v []string)`

SetSignatureRequestNotificationEmails sets SignatureRequestNotificationEmails field to given value.

### HasSignatureRequestNotificationEmails

`func (o *UpdateTemplateRequest) HasSignatureRequestNotificationEmails() bool`

HasSignatureRequestNotificationEmails returns a boolean if a field has been set.

### GetSignatureRequestReplyTo

`func (o *UpdateTemplateRequest) GetSignatureRequestReplyTo() string`

GetSignatureRequestReplyTo returns the SignatureRequestReplyTo field if non-nil, zero value otherwise.

### GetSignatureRequestReplyToOk

`func (o *UpdateTemplateRequest) GetSignatureRequestReplyToOk() (*string, bool)`

GetSignatureRequestReplyToOk returns a tuple with the SignatureRequestReplyTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestReplyTo

`func (o *UpdateTemplateRequest) SetSignatureRequestReplyTo(v string)`

SetSignatureRequestReplyTo sets SignatureRequestReplyTo field to given value.

### HasSignatureRequestReplyTo

`func (o *UpdateTemplateRequest) HasSignatureRequestReplyTo() bool`

HasSignatureRequestReplyTo returns a boolean if a field has been set.

### SetSignatureRequestReplyToNil

`func (o *UpdateTemplateRequest) SetSignatureRequestReplyToNil(b bool)`

 SetSignatureRequestReplyToNil sets the value for SignatureRequestReplyTo to be an explicit nil

### UnsetSignatureRequestReplyTo
`func (o *UpdateTemplateRequest) UnsetSignatureRequestReplyTo()`

UnsetSignatureRequestReplyTo ensures that no value is present for SignatureRequestReplyTo, not even an explicit nil
### GetSignatureRequestSigningUrl

`func (o *UpdateTemplateRequest) GetSignatureRequestSigningUrl() string`

GetSignatureRequestSigningUrl returns the SignatureRequestSigningUrl field if non-nil, zero value otherwise.

### GetSignatureRequestSigningUrlOk

`func (o *UpdateTemplateRequest) GetSignatureRequestSigningUrlOk() (*string, bool)`

GetSignatureRequestSigningUrlOk returns a tuple with the SignatureRequestSigningUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestSigningUrl

`func (o *UpdateTemplateRequest) SetSignatureRequestSigningUrl(v string)`

SetSignatureRequestSigningUrl sets SignatureRequestSigningUrl field to given value.

### HasSignatureRequestSigningUrl

`func (o *UpdateTemplateRequest) HasSignatureRequestSigningUrl() bool`

HasSignatureRequestSigningUrl returns a boolean if a field has been set.

### SetSignatureRequestSigningUrlNil

`func (o *UpdateTemplateRequest) SetSignatureRequestSigningUrlNil(b bool)`

 SetSignatureRequestSigningUrlNil sets the value for SignatureRequestSigningUrl to be an explicit nil

### UnsetSignatureRequestSigningUrl
`func (o *UpdateTemplateRequest) UnsetSignatureRequestSigningUrl()`

UnsetSignatureRequestSigningUrl ensures that no value is present for SignatureRequestSigningUrl, not even an explicit nil
### GetSuccessTitle

`func (o *UpdateTemplateRequest) GetSuccessTitle() string`

GetSuccessTitle returns the SuccessTitle field if non-nil, zero value otherwise.

### GetSuccessTitleOk

`func (o *UpdateTemplateRequest) GetSuccessTitleOk() (*string, bool)`

GetSuccessTitleOk returns a tuple with the SuccessTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessTitle

`func (o *UpdateTemplateRequest) SetSuccessTitle(v string)`

SetSuccessTitle sets SuccessTitle field to given value.

### HasSuccessTitle

`func (o *UpdateTemplateRequest) HasSuccessTitle() bool`

HasSuccessTitle returns a boolean if a field has been set.

### SetSuccessTitleNil

`func (o *UpdateTemplateRequest) SetSuccessTitleNil(b bool)`

 SetSuccessTitleNil sets the value for SuccessTitle to be an explicit nil

### UnsetSuccessTitle
`func (o *UpdateTemplateRequest) UnsetSuccessTitle()`

UnsetSuccessTitle ensures that no value is present for SuccessTitle, not even an explicit nil
### GetSuccessMessage

`func (o *UpdateTemplateRequest) GetSuccessMessage() string`

GetSuccessMessage returns the SuccessMessage field if non-nil, zero value otherwise.

### GetSuccessMessageOk

`func (o *UpdateTemplateRequest) GetSuccessMessageOk() (*string, bool)`

GetSuccessMessageOk returns a tuple with the SuccessMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessMessage

`func (o *UpdateTemplateRequest) SetSuccessMessage(v string)`

SetSuccessMessage sets SuccessMessage field to given value.

### HasSuccessMessage

`func (o *UpdateTemplateRequest) HasSuccessMessage() bool`

HasSuccessMessage returns a boolean if a field has been set.

### SetSuccessMessageNil

`func (o *UpdateTemplateRequest) SetSuccessMessageNil(b bool)`

 SetSuccessMessageNil sets the value for SuccessMessage to be an explicit nil

### UnsetSuccessMessage
`func (o *UpdateTemplateRequest) UnsetSuccessMessage()`

UnsetSuccessMessage ensures that no value is present for SuccessMessage, not even an explicit nil
### GetShowFillAgainButton

`func (o *UpdateTemplateRequest) GetShowFillAgainButton() bool`

GetShowFillAgainButton returns the ShowFillAgainButton field if non-nil, zero value otherwise.

### GetShowFillAgainButtonOk

`func (o *UpdateTemplateRequest) GetShowFillAgainButtonOk() (*bool, bool)`

GetShowFillAgainButtonOk returns a tuple with the ShowFillAgainButton field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowFillAgainButton

`func (o *UpdateTemplateRequest) SetShowFillAgainButton(v bool)`

SetShowFillAgainButton sets ShowFillAgainButton field to given value.

### HasShowFillAgainButton

`func (o *UpdateTemplateRequest) HasShowFillAgainButton() bool`

HasShowFillAgainButton returns a boolean if a field has been set.

### GetFormSectionsInOrder

`func (o *UpdateTemplateRequest) GetFormSectionsInOrder() bool`

GetFormSectionsInOrder returns the FormSectionsInOrder field if non-nil, zero value otherwise.

### GetFormSectionsInOrderOk

`func (o *UpdateTemplateRequest) GetFormSectionsInOrderOk() (*bool, bool)`

GetFormSectionsInOrderOk returns a tuple with the FormSectionsInOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSectionsInOrder

`func (o *UpdateTemplateRequest) SetFormSectionsInOrder(v bool)`

SetFormSectionsInOrder sets FormSectionsInOrder field to given value.

### HasFormSectionsInOrder

`func (o *UpdateTemplateRequest) HasFormSectionsInOrder() bool`

HasFormSectionsInOrder returns a boolean if a field has been set.

### GetDefaults

`func (o *UpdateTemplateRequest) GetDefaults() TemplateDefaultsInput`

GetDefaults returns the Defaults field if non-nil, zero value otherwise.

### GetDefaultsOk

`func (o *UpdateTemplateRequest) GetDefaultsOk() (*TemplateDefaultsInput, bool)`

GetDefaultsOk returns a tuple with the Defaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaults

`func (o *UpdateTemplateRequest) SetDefaults(v TemplateDefaultsInput)`

SetDefaults sets Defaults field to given value.

### HasDefaults

`func (o *UpdateTemplateRequest) HasDefaults() bool`

HasDefaults returns a boolean if a field has been set.

### GetFieldDependencies

`func (o *UpdateTemplateRequest) GetFieldDependencies() []TemplateFieldDependencyInput`

GetFieldDependencies returns the FieldDependencies field if non-nil, zero value otherwise.

### GetFieldDependenciesOk

`func (o *UpdateTemplateRequest) GetFieldDependenciesOk() (*[]TemplateFieldDependencyInput, bool)`

GetFieldDependenciesOk returns a tuple with the FieldDependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldDependencies

`func (o *UpdateTemplateRequest) SetFieldDependencies(v []TemplateFieldDependencyInput)`

SetFieldDependencies sets FieldDependencies field to given value.

### HasFieldDependencies

`func (o *UpdateTemplateRequest) HasFieldDependencies() bool`

HasFieldDependencies returns a boolean if a field has been set.

### GetFieldGroups

`func (o *UpdateTemplateRequest) GetFieldGroups() []FieldGroupInput`

GetFieldGroups returns the FieldGroups field if non-nil, zero value otherwise.

### GetFieldGroupsOk

`func (o *UpdateTemplateRequest) GetFieldGroupsOk() (*[]FieldGroupInput, bool)`

GetFieldGroupsOk returns a tuple with the FieldGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldGroups

`func (o *UpdateTemplateRequest) SetFieldGroups(v []FieldGroupInput)`

SetFieldGroups sets FieldGroups field to given value.

### HasFieldGroups

`func (o *UpdateTemplateRequest) HasFieldGroups() bool`

HasFieldGroups returns a boolean if a field has been set.

### GetFormSections

`func (o *UpdateTemplateRequest) GetFormSections() []TemplateFormSectionInput`

GetFormSections returns the FormSections field if non-nil, zero value otherwise.

### GetFormSectionsOk

`func (o *UpdateTemplateRequest) GetFormSectionsOk() (*[]TemplateFormSectionInput, bool)`

GetFormSectionsOk returns a tuple with the FormSections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSections

`func (o *UpdateTemplateRequest) SetFormSections(v []TemplateFormSectionInput)`

SetFormSections sets FormSections field to given value.

### HasFormSections

`func (o *UpdateTemplateRequest) HasFormSections() bool`

HasFormSections returns a boolean if a field has been set.

### GetSignerRoles

`func (o *UpdateTemplateRequest) GetSignerRoles() []TemplateSignerRoleInput`

GetSignerRoles returns the SignerRoles field if non-nil, zero value otherwise.

### GetSignerRolesOk

`func (o *UpdateTemplateRequest) GetSignerRolesOk() (*[]TemplateSignerRoleInput, bool)`

GetSignerRolesOk returns a tuple with the SignerRoles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignerRoles

`func (o *UpdateTemplateRequest) SetSignerRoles(v []TemplateSignerRoleInput)`

SetSignerRoles sets SignerRoles field to given value.

### HasSignerRoles

`func (o *UpdateTemplateRequest) HasSignerRoles() bool`

HasSignerRoles returns a boolean if a field has been set.

### GetSignatureRequestCc

`func (o *UpdateTemplateRequest) GetSignatureRequestCc() []string`

GetSignatureRequestCc returns the SignatureRequestCc field if non-nil, zero value otherwise.

### GetSignatureRequestCcOk

`func (o *UpdateTemplateRequest) GetSignatureRequestCcOk() (*[]string, bool)`

GetSignatureRequestCcOk returns a tuple with the SignatureRequestCc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestCc

`func (o *UpdateTemplateRequest) SetSignatureRequestCc(v []string)`

SetSignatureRequestCc sets SignatureRequestCc field to given value.

### HasSignatureRequestCc

`func (o *UpdateTemplateRequest) HasSignatureRequestCc() bool`

HasSignatureRequestCc returns a boolean if a field has been set.

### GetPredefinedFields

`func (o *UpdateTemplateRequest) GetPredefinedFields() []PredefinedFieldInput`

GetPredefinedFields returns the PredefinedFields field if non-nil, zero value otherwise.

### GetPredefinedFieldsOk

`func (o *UpdateTemplateRequest) GetPredefinedFieldsOk() (*[]PredefinedFieldInput, bool)`

GetPredefinedFieldsOk returns a tuple with the PredefinedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredefinedFields

`func (o *UpdateTemplateRequest) SetPredefinedFields(v []PredefinedFieldInput)`

SetPredefinedFields sets PredefinedFields field to given value.

### HasPredefinedFields

`func (o *UpdateTemplateRequest) HasPredefinedFields() bool`

HasPredefinedFields returns a boolean if a field has been set.

### GetPredefinedFieldsSampleData

`func (o *UpdateTemplateRequest) GetPredefinedFieldsSampleData() map[string]interface{}`

GetPredefinedFieldsSampleData returns the PredefinedFieldsSampleData field if non-nil, zero value otherwise.

### GetPredefinedFieldsSampleDataOk

`func (o *UpdateTemplateRequest) GetPredefinedFieldsSampleDataOk() (*map[string]interface{}, bool)`

GetPredefinedFieldsSampleDataOk returns a tuple with the PredefinedFieldsSampleData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredefinedFieldsSampleData

`func (o *UpdateTemplateRequest) SetPredefinedFieldsSampleData(v map[string]interface{})`

SetPredefinedFieldsSampleData sets PredefinedFieldsSampleData field to given value.

### HasPredefinedFieldsSampleData

`func (o *UpdateTemplateRequest) HasPredefinedFieldsSampleData() bool`

HasPredefinedFieldsSampleData returns a boolean if a field has been set.

### SetPredefinedFieldsSampleDataNil

`func (o *UpdateTemplateRequest) SetPredefinedFieldsSampleDataNil(b bool)`

 SetPredefinedFieldsSampleDataNil sets the value for PredefinedFieldsSampleData to be an explicit nil

### UnsetPredefinedFieldsSampleData
`func (o *UpdateTemplateRequest) UnsetPredefinedFieldsSampleData()`

UnsetPredefinedFieldsSampleData ensures that no value is present for PredefinedFieldsSampleData, not even an explicit nil
### GetHtml

`func (o *UpdateTemplateRequest) GetHtml() string`

GetHtml returns the Html field if non-nil, zero value otherwise.

### GetHtmlOk

`func (o *UpdateTemplateRequest) GetHtmlOk() (*string, bool)`

GetHtmlOk returns a tuple with the Html field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtml

`func (o *UpdateTemplateRequest) SetHtml(v string)`

SetHtml sets Html field to given value.

### HasHtml

`func (o *UpdateTemplateRequest) HasHtml() bool`

HasHtml returns a boolean if a field has been set.

### SetHtmlNil

`func (o *UpdateTemplateRequest) SetHtmlNil(b bool)`

 SetHtmlNil sets the value for Html to be an explicit nil

### UnsetHtml
`func (o *UpdateTemplateRequest) UnsetHtml()`

UnsetHtml ensures that no value is present for Html, not even an explicit nil
### GetScss

`func (o *UpdateTemplateRequest) GetScss() string`

GetScss returns the Scss field if non-nil, zero value otherwise.

### GetScssOk

`func (o *UpdateTemplateRequest) GetScssOk() (*string, bool)`

GetScssOk returns a tuple with the Scss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScss

`func (o *UpdateTemplateRequest) SetScss(v string)`

SetScss sets Scss field to given value.

### HasScss

`func (o *UpdateTemplateRequest) HasScss() bool`

HasScss returns a boolean if a field has been set.

### SetScssNil

`func (o *UpdateTemplateRequest) SetScssNil(b bool)`

 SetScssNil sets the value for Scss to be an explicit nil

### UnsetScss
`func (o *UpdateTemplateRequest) UnsetScss()`

UnsetScss ensures that no value is present for Scss, not even an explicit nil
### GetHeaderHtml

`func (o *UpdateTemplateRequest) GetHeaderHtml() string`

GetHeaderHtml returns the HeaderHtml field if non-nil, zero value otherwise.

### GetHeaderHtmlOk

`func (o *UpdateTemplateRequest) GetHeaderHtmlOk() (*string, bool)`

GetHeaderHtmlOk returns a tuple with the HeaderHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHtml

`func (o *UpdateTemplateRequest) SetHeaderHtml(v string)`

SetHeaderHtml sets HeaderHtml field to given value.

### HasHeaderHtml

`func (o *UpdateTemplateRequest) HasHeaderHtml() bool`

HasHeaderHtml returns a boolean if a field has been set.

### SetHeaderHtmlNil

`func (o *UpdateTemplateRequest) SetHeaderHtmlNil(b bool)`

 SetHeaderHtmlNil sets the value for HeaderHtml to be an explicit nil

### UnsetHeaderHtml
`func (o *UpdateTemplateRequest) UnsetHeaderHtml()`

UnsetHeaderHtml ensures that no value is present for HeaderHtml, not even an explicit nil
### GetFooterHtml

`func (o *UpdateTemplateRequest) GetFooterHtml() string`

GetFooterHtml returns the FooterHtml field if non-nil, zero value otherwise.

### GetFooterHtmlOk

`func (o *UpdateTemplateRequest) GetFooterHtmlOk() (*string, bool)`

GetFooterHtmlOk returns a tuple with the FooterHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooterHtml

`func (o *UpdateTemplateRequest) SetFooterHtml(v string)`

SetFooterHtml sets FooterHtml field to given value.

### HasFooterHtml

`func (o *UpdateTemplateRequest) HasFooterHtml() bool`

HasFooterHtml returns a boolean if a field has been set.

### SetFooterHtmlNil

`func (o *UpdateTemplateRequest) SetFooterHtmlNil(b bool)`

 SetFooterHtmlNil sets the value for FooterHtml to be an explicit nil

### UnsetFooterHtml
`func (o *UpdateTemplateRequest) UnsetFooterHtml()`

UnsetFooterHtml ensures that no value is present for FooterHtml, not even an explicit nil
### GetHtmlEngineOptions

`func (o *UpdateTemplateRequest) GetHtmlEngineOptions() HtmlEngineOptionsInput`

GetHtmlEngineOptions returns the HtmlEngineOptions field if non-nil, zero value otherwise.

### GetHtmlEngineOptionsOk

`func (o *UpdateTemplateRequest) GetHtmlEngineOptionsOk() (*HtmlEngineOptionsInput, bool)`

GetHtmlEngineOptionsOk returns a tuple with the HtmlEngineOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEngineOptions

`func (o *UpdateTemplateRequest) SetHtmlEngineOptions(v HtmlEngineOptionsInput)`

SetHtmlEngineOptions sets HtmlEngineOptions field to given value.

### HasHtmlEngineOptions

`func (o *UpdateTemplateRequest) HasHtmlEngineOptions() bool`

HasHtmlEngineOptions returns a boolean if a field has been set.

### SetHtmlEngineOptionsNil

`func (o *UpdateTemplateRequest) SetHtmlEngineOptionsNil(b bool)`

 SetHtmlEngineOptionsNil sets the value for HtmlEngineOptions to be an explicit nil

### UnsetHtmlEngineOptions
`func (o *UpdateTemplateRequest) UnsetHtmlEngineOptions()`

UnsetHtmlEngineOptions ensures that no value is present for HtmlEngineOptions, not even an explicit nil
### GetHtmlEscapeData

`func (o *UpdateTemplateRequest) GetHtmlEscapeData() bool`

GetHtmlEscapeData returns the HtmlEscapeData field if non-nil, zero value otherwise.

### GetHtmlEscapeDataOk

`func (o *UpdateTemplateRequest) GetHtmlEscapeDataOk() (*bool, bool)`

GetHtmlEscapeDataOk returns a tuple with the HtmlEscapeData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEscapeData

`func (o *UpdateTemplateRequest) SetHtmlEscapeData(v bool)`

SetHtmlEscapeData sets HtmlEscapeData field to given value.

### HasHtmlEscapeData

`func (o *UpdateTemplateRequest) HasHtmlEscapeData() bool`

HasHtmlEscapeData returns a boolean if a field has been set.

### GetMarkdown

`func (o *UpdateTemplateRequest) GetMarkdown() bool`

GetMarkdown returns the Markdown field if non-nil, zero value otherwise.

### GetMarkdownOk

`func (o *UpdateTemplateRequest) GetMarkdownOk() (*bool, bool)`

GetMarkdownOk returns a tuple with the Markdown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkdown

`func (o *UpdateTemplateRequest) SetMarkdown(v bool)`

SetMarkdown sets Markdown field to given value.

### HasMarkdown

`func (o *UpdateTemplateRequest) HasMarkdown() bool`

HasMarkdown returns a boolean if a field has been set.

### GetHtmlEngine

`func (o *UpdateTemplateRequest) GetHtmlEngine() TemplateHTMLEngine`

GetHtmlEngine returns the HtmlEngine field if non-nil, zero value otherwise.

### GetHtmlEngineOk

`func (o *UpdateTemplateRequest) GetHtmlEngineOk() (*TemplateHTMLEngine, bool)`

GetHtmlEngineOk returns a tuple with the HtmlEngine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEngine

`func (o *UpdateTemplateRequest) SetHtmlEngine(v TemplateHTMLEngine)`

SetHtmlEngine sets HtmlEngine field to given value.

### HasHtmlEngine

`func (o *UpdateTemplateRequest) HasHtmlEngine() bool`

HasHtmlEngine returns a boolean if a field has been set.

### GetLayout

`func (o *UpdateTemplateRequest) GetLayout() map[string]interface{}`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *UpdateTemplateRequest) GetLayoutOk() (*map[string]interface{}, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *UpdateTemplateRequest) SetLayout(v map[string]interface{})`

SetLayout sets Layout field to given value.

### HasLayout

`func (o *UpdateTemplateRequest) HasLayout() bool`

HasLayout returns a boolean if a field has been set.

### SetLayoutNil

`func (o *UpdateTemplateRequest) SetLayoutNil(b bool)`

 SetLayoutNil sets the value for Layout to be an explicit nil

### UnsetLayout
`func (o *UpdateTemplateRequest) UnsetLayout()`

UnsetLayout ensures that no value is present for Layout, not even an explicit nil
### GetOverrideAccountExpiry

`func (o *UpdateTemplateRequest) GetOverrideAccountExpiry() bool`

GetOverrideAccountExpiry returns the OverrideAccountExpiry field if non-nil, zero value otherwise.

### GetOverrideAccountExpiryOk

`func (o *UpdateTemplateRequest) GetOverrideAccountExpiryOk() (*bool, bool)`

GetOverrideAccountExpiryOk returns a tuple with the OverrideAccountExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideAccountExpiry

`func (o *UpdateTemplateRequest) SetOverrideAccountExpiry(v bool)`

SetOverrideAccountExpiry sets OverrideAccountExpiry field to given value.

### HasOverrideAccountExpiry

`func (o *UpdateTemplateRequest) HasOverrideAccountExpiry() bool`

HasOverrideAccountExpiry returns a boolean if a field has been set.

### GetSingleUse

`func (o *UpdateTemplateRequest) GetSingleUse() bool`

GetSingleUse returns the SingleUse field if non-nil, zero value otherwise.

### GetSingleUseOk

`func (o *UpdateTemplateRequest) GetSingleUseOk() (*bool, bool)`

GetSingleUseOk returns a tuple with the SingleUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSingleUse

`func (o *UpdateTemplateRequest) SetSingleUse(v bool)`

SetSingleUse sets SingleUse field to given value.

### HasSingleUse

`func (o *UpdateTemplateRequest) HasSingleUse() bool`

HasSingleUse returns a boolean if a field has been set.

### GetSyncFields

`func (o *UpdateTemplateRequest) GetSyncFields() bool`

GetSyncFields returns the SyncFields field if non-nil, zero value otherwise.

### GetSyncFieldsOk

`func (o *UpdateTemplateRequest) GetSyncFieldsOk() (*bool, bool)`

GetSyncFieldsOk returns a tuple with the SyncFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSyncFields

`func (o *UpdateTemplateRequest) SetSyncFields(v bool)`

SetSyncFields sets SyncFields field to given value.

### HasSyncFields

`func (o *UpdateTemplateRequest) HasSyncFields() bool`

HasSyncFields returns a boolean if a field has been set.


[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


