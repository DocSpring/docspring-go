# Template

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The template's ID. | 
**Name** | **NullableString** | The template's name. | 
**Description** | **NullableString** | Shown under the template's name at the top of its hosted forms, and used as their meta description. Not shown on embedded forms or signature requests. | 
**TemplateType** | [**TemplateType**](TemplateType.md) | `pdf`: fields placed on an uploaded PDF. `html`: a PDF rendered from HTML and SCSS. `docx`: a Word document with tags where the data goes, which makes Word documents or PDFs. `page_designer`: a page design, a PDF laid out in the Page Designer from its `layout`. `xfa_form`: an uploaded XFA form (an Adobe LiveCycle or AEM form, such as IRCC's and USCIS's), filled as Adobe Acrobat Reader fills it, with fields that come from the form. A PDF holding a dynamic XFA form makes an XFA Form even when the request asks for `pdf`: a PDF template can't fill it. It can't be changed after the template is created. | 
**OutputFormat** | [**OutputFormat**](OutputFormat.md) | What each submission makes unless its request sets `output_formats`: `docx` (a Word document), `odt` (an OpenDocument file, converted from the Word document) or `pdf`. A Word template's is chosen when it's created; other templates always make PDFs. A Word template that encrypts its PDFs makes PDFs, because Word documents and OpenDocument files can't be password-protected. | 
**Ready** | **bool** | Whether the template can make documents. HTML templates and page designs are always ready. A PDF template is ready once DocSpring has stored its PDF, made an image of each page and finished looking for fields on each page, which can be after `document.state` becomes `processed`. A PDF template with no PDF (`document` is null) isn't ready. A Word template is ready once it has a Word document (a `document_url`'s has been downloaded). | 
**Document** | [**NullableTemplateDocument**](TemplateDocument.md) | The PDF of a PDF template, or the Word document of a Word template. Null for HTML templates, and for a PDF template that has no PDF yet. A template created from a `document_url` has one, with no file, while it's downloaded. | 
**ParentFolderId** | **NullableString** | The ID of the folder the template is in. Null for a template at the root. Setting it moves the template and all of its published versions. | 
**Path** | **string** | The path of the folder the template is in, such as `/Contracts`. `/` for a template at the root. | 
**LatestVersion** | **NullableString** | The template's latest published version. Null if no version has been published. | 
**VersionPublishedAt** | **NullableTime** | When this version was published. Null for the draft. | 
**Locked** | **bool** | A locked template can't be changed or deleted until it's unlocked (`locked` can always be changed). | 
**LastChangedAt** | **NullableTime** | When the draft was last changed. | 
**CreatedAt** | **time.Time** | When the template was created. | 
**UpdatedAt** | **time.Time** | When the template was last updated. | 
**PageList** | [**NullableTemplatePageList**](TemplatePageList.md) | A PDF template's pages in the order its generated PDFs have them, when they've been reordered or deleted, or blank pages added (the Pages tab in the template editor). Null when generated PDFs have the PDF's pages in order, and for other templates. Setting it to null puts the PDF's pages back in order and removes the blank pages. Replacing the PDF resets it. Fields stay on their pages: a deleted page's fields are kept, and left out of the template's fields, its schema and generated PDFs until the page is back. A blank page with fields can be deleted (left out of `pages`), but not removed from `blank_pages`. | 
**Version** | **NullableString** | The published version this is, such as `1.2.0`. Null for the draft. | 
**AddSignatureRequestSubmissionIdFooters** | **bool** | Print the submission ID in the footer of each page of PDFs signed through signature requests. | 
**AiFieldNamingLanguage** | [**NullableAiFieldNamingLanguage**](AiFieldNamingLanguage.md) | The language AI field setup names fields in: `auto` uses the form's language when it's written in the Latin alphabet without accents, and English otherwise; `english` always uses English; `form_language` uses the form's language and script. New templates take it from your account's template settings. Null for HTML templates. | 
**AllowAdditionalProperties** | **bool** | Accept submission data with properties that aren't fields of the template. | 
**AllowSkippingOptionalFields** | **bool** | Visual Forms JS 2.16.0 to 2.23.0 only: with it on, Continue takes the place of Next once the required fields are filled in. Later versions use `continue_before_optional_fields`. | 
**ContinueBeforeOptionalFields** | **bool** | Visual forms and signature request forms show the Continue button next to Next as soon as the required fields are filled in, without visiting each optional field. Turned off, Continue shows in place of Next only once every field has a value or has been visited. The `allowSkippingOptionalFields` embed option overrides it. | 
**DefaultFormMode** | [**TemplateFormMode**](TemplateFormMode.md) | The hosted form that /templates/{template_id}/form shows when its URL has no `mode` parameter: `web` (the web form), `visual` (the visual form, where fields are filled in on the PDF) or `dual` (both, in tabs). Only PDF templates have a visual form, so other templates accept only `web`. | 
**EditableSubmissions** | **bool** | Generate PDFs whose text and check fields stay fillable, with an empty signature field where a signature or initials field has no signature ("Generate Editable PDFs"). A submission's `editable` overrides it. | 
**EmbedDomains** | **[]string** | The sites that can embed the template's live signature requests, its embedded template editor and its visual form: a host such as `app.example.com`, with an optional leading wildcard (`*.example.com`), port (`localhost:3000`) or scheme (`https://app.example.com`; without one, `http` and `https` both work), without a path. Each one is stored in lowercase, without a trailing slash. Browsers open a live signature request in a frame only on these sites (and DocSpring's), so with an empty list it can't be embedded anywhere; a test signature request can be embedded on any site. The embedded template editor loads only for a page on one of these sites (by its Referer or Origin header), and on any site when the list is empty. A visual form embedded with Visual Forms JS loads only on these sites, and on any site when the list is empty. Web Forms JS isn't restricted. | 
**EmbedEditAllowSettings** | **bool** | Allow the embedded template editor to change sensitive template settings (webhooks, redirect URL, encryption, public access, expiration and so on). | 
**EmbedEditAllowVersioning** | **bool** | Allow the embedded template editor to publish, restore, compare and delete published versions. | 
**EmbedEditAllowDocumentReplacement** | **bool** | Allow the embedded template editor to replace the template's PDF. | 
**EncryptPdfs** | **bool** | Encrypt generated PDFs with `encrypt_pdfs_password`. A Word template can only encrypt its PDFs when its `output_format` is `pdf`, because Word documents and OpenDocument files can't be password-protected. | 
**HasEncryptPdfsPassword** | **bool** | Whether `encrypt_pdfs_password` is set. | 
**ExpireSubmissions** | **bool** | Delete each submission's data and files after `expire_after` `expiration_interval`, when `override_account_expiry` is on. | 
**ExpireAfter** | **int32** | How many `expiration_interval`s a submission's data and PDF are kept for, when `expire_submissions` and `override_account_expiry` are on. At most 5256000 (10 years in minutes). | 
**ExpirationInterval** | [**ExpirationInterval**](ExpirationInterval.md) | The unit of `expire_after`. | 
**MergeAuditTrailPdf** | **bool** | Add the audit trail to the end of PDFs signed through signature requests. | 
**ParseDatesUsingTemplateDateFormat** | **bool** | Date fields also accept NN/NN/YYYY dates (with slashes, dashes or dots), read in the order of the template's default date format: month first for %m/%d/%Y, day first for %d/%m/%Y. When false, date fields only accept YYYY-MM-DD. Applies to PDF templates: an HTML or Word template's date fields only accept YYYY-MM-DD. Date fields that include a time take RFC 3339 date-times either way. | 
**PublicSubmissions** | **bool** | Allow anyone with a submission's ID to download its PDF. | 
**PublicWebForm** | **bool** | Allow anyone to fill in the template's web form. | 
**RedirectUrl** | **NullableString** | Where the web form sends people after they submit it, instead of showing its success screen. After its `?` or `#`, it can have variables such as `{{ data.first_name }}`, which the form fills in with what they submitted. | 
**SignatureRequestDisclosureUrl** | **NullableString** | Your own electronic records and signatures disclosure: the page that "I agree to use electronic records and signatures" links to on the signing form, where you tell signers how to get a paper copy and how to withdraw their consent. Null links to DocSpring's disclosure. The audit trail records the page each signer was shown. | 
**SignatureRequestEmailAttachments** | [**NullableSignatureRequestEmailAttachments**](SignatureRequestEmailAttachments.md) | How DocSpring's completed emails send the signed PDF to your signers and CCs: `attachment` (attached, or a download link when it's too big to attach) or `link` (a download link). Null uses your account's rule: a link if your account has signed a BAA, otherwise attached. A signature request uses the value it had when the request was created. | 
**SignatureRequestFromAddress** | **NullableString** | The address DocSpring's emails to your signers come from: an address at one of your verified email domains, on the Growth plan or higher. Null sends them from DocSpring's shared address, with "via DocSpring" after the sender name. | 
**SignatureRequestIncludeSigningToken** | **bool** | Puts a signing token in `signature_request_signing_url`, as `{{ token_id }}` and `{{ token_secret }}`, so your page can open the signing form without creating a token itself. The email then carries a credential: anyone who has it can open the form and sign. | 
**SignatureRequestFromName** | **NullableString** | The sender name on the emails DocSpring sends your signers, as in "Acme via DocSpring". It can't contain an email address, a website or quotes. Null uses your account's name. | 
**SignatureRequestNotificationEmails** | **[]string** | Who DocSpring tells when a signature request's document is completed or declined, or an email bounces or can't be sent: members of your DocSpring team or addresses at your verified email domains. Empty means your account's owner. A submission's `notification_emails` replaces them. | 
**SignatureRequestReplyTo** | **NullableString** | Where your signers' replies to DocSpring's emails go: a member of your DocSpring team or an address at one of your verified email domains. Null means your account's owner. A submission's `reply_to` replaces it. | 
**SignatureRequestSigningUrl** | **NullableString** | A page on your own site that the button in DocSpring's email to a signer opens, instead of DocSpring's signing page: an https URL on one of your verified email domains or a subdomain of one, on the Growth plan or higher. It must include `{{ signature_request_id }}`. Your page authenticates the signer, creates a token for the signature request, and opens the signing form with it. Null links to DocSpring's signing page. | 
**SuccessTitle** | **NullableString** | The title of the web form's success screen. When it's null or empty, the screen says "Thanks for filling out" and the template's name. It can have variables such as `{{ data.first_name }}`. | 
**SuccessMessage** | **NullableString** | A message under the title of the web form's success screen, as plain text. Line breaks show, and web addresses become links. It can have variables such as `{{ data.first_name }}`. | 
**ShowFillAgainButton** | **bool** | Whether the web form's success screen has a "Fill out again" button, which clears the form so someone can fill it in again. | 
**FormSectionsInOrder** | **bool** | Whether a web form with sections makes people fill them out in order. When true, a later section stays locked until they reach it with Next. When false, they can open any section from the list, and Next and Submit still check their answers. | 
**LastChangedBy** | [**NullableTemplateActor**](TemplateActor.md) | Who last changed the draft: a user in your account, an API token, or someone using the embedded template editor. Null if no change has been recorded. | 
**Defaults** | [**TemplateDefaults**](TemplateDefaults.md) |  | 
**FieldDependencies** | [**[]TemplateFieldDependency**](TemplateFieldDependency.md) | Conditional logic: each rule shows or hides its target fields, or makes them required, depending on the values of other fields. | 
**FieldGroups** | [**[]FieldGroup**](FieldGroup.md) | The groups of the template's fields, with their settings. A field's name puts it in groups: `address/city` is in the group `address`, and `items/0/price` is in the list `items` and its items' group `items/~`. | 
**FormSections** | [**[]TemplateFormSection**](TemplateFormSection.md) | The web form's sections, in order: Web Forms JS and the hosted web form show one section at a time. Empty when the template has none, and the web form shows all of its fields together, in the order the fields endpoint lists them. A field that no section lists (one added later) goes after the field before it in that order, in that field's section. | 
**SignerRoles** | [**[]TemplateSignerRole**](TemplateSignerRole.md) | The people who sign the template's submissions, in order. A field's `signer_role` says which signer fills it in or signs it, and a signature request's `role` says which signer it's for. Role N is also `Signer N`. Setting it replaces the whole list: a role left out is deleted, and its fields are left unassigned. Without roles (an empty list), a template's signers are Signer 1, Signer 2 and so on, and each signature request lists the fields its signer fills in or signs. | 
**SignatureRequestCc** | **[]string** | Who gets a copy of the completed document when DocSpring emails a submission's signers, with the submission's `cc`: email addresses, or `{{ variables }}` that name an address in the submission's data, such as `{{ agent.email }}`. A value the data doesn't have prints nothing, and an address that comes out blank is left out. The data has to have the value, so it's one of the template's fields (one the sender fills in) or the template allows additional properties: setting a variable that isn't a field is a `422` otherwise. They don't sign. Setting it replaces the whole list. | 
**PredefinedFields** | [**[]PredefinedField**](PredefinedField.md) | The field names that people using the embedded template editor choose from, each with the data type and settings a field gets when it's given that name. Setting it replaces the whole list; an empty list turns them off. | 
**PredefinedFieldsSampleData** | **map[string]interface{}** | Sample submission data that sets `predefined_fields`: each value becomes a predefined field, with a type that fits it (`string`, `number`, `boolean`, `date`, `email` or `url`) and `required_in_template` true. Nested objects and arrays become names with `/`, such as `customer/email`. Without `predefined_fields` in the same request, it replaces them; with them, it adds to them and sets the types of the ones it has values for. | 
**Html** | **NullableString** | The HTML of an HTML template, as a Liquid template. Null for other templates. | 
**Scss** | **NullableString** | The SCSS of an HTML template. | 
**HeaderHtml** | **NullableString** | The HTML printed at the top of each page of an HTML template. | 
**FooterHtml** | **NullableString** | The HTML printed at the bottom of each page of an HTML template. | 
**HtmlEngineOptions** | [**NullableHtmlEngineOptions**](HtmlEngineOptions.md) | How an HTML template's PDFs are printed. Null for other templates. Setting it replaces the whole object: options left out use their defaults. | 
**HtmlEscapeData** | **NullableBool** | Whether an HTML template HTML-escapes the values it prints. When true, `{{ value }}` prints a value as text, so a `&lt;` or `&amp;` in it is printed as that character, and `{{ value | raw }}` prints a value as HTML. New HTML templates default to true. Templates created before October 2026, or with API v1 (except Markdown templates), default to false, which prints every value as HTML. Null for other templates. | 
**Markdown** | **NullableBool** | Whether an HTML template's `html` is Markdown: GitHub Flavored Markdown, which can also hold HTML. DocSpring renders its Liquid, then converts it to HTML, and values it prints are never read as Markdown. The header and footer HTML stay HTML. A Markdown template created without `scss` gets DocSpring's Markdown stylesheet. Defaults to false. Null for other templates. | 
**HtmlEngine** | [**NullableTemplateHTMLEngine**](TemplateHTMLEngine.md) | What renders an HTML template's PDFs: `standard` (DocSpring's own renderer, much faster, and its previews follow your changes in the template editor) or `chromium` (headless Chrome, for JavaScript and the CSS that `standard` doesn't support). New HTML templates use your account's default for new templates of their kind, Markdown or not (`standard` unless your account chose `chromium`). Null for other templates. | 
**Layout** | **map[string]interface{}** | A page design's layout: its page setup, its sections and the elements placed in them, in the Page Designer layout format (https://docspring.com/docs/page-designer/layout-format/). Its JSON Schema is at https://docspring.com/schemas/page-designer/layout.v1.json. Null for other templates. Setting it replaces the whole layout, and DocSpring adds a field for each value it reads. Left out when a page design is created, it starts with an empty page. | 
**EmbedEditToken** | **NullableString** | The token that opens the template in the embedded template editor. | 
**Versions** | [**[]TemplateVersion**](TemplateVersion.md) | The template's published versions, newest first (up to 100). | 
**OverrideAccountExpiry** | **bool** | Whether the template's own expiry (`expire_submissions`, `expire_after` and `expiration_interval`) decides when all its submissions are deleted, with or without signature requests, including keeping them until you delete them. When false, the account's expiry settings do. Turning `expire_submissions` on also turns this on, unless the same request sets it, and so does creating a template with `expire_submissions` on or off. | 
**SingleUse** | **bool** | Whether the template is a document sent for signature once. A single-use template isn't in the list of templates and doesn't count toward the plan's templates, and it makes one live signature request (test requests are unlimited). A live submission without signature requests is refused. Set it to false to save the document as a template, which is refused when the plan has no room for another template. A template can't be made single-use after it's created. | 

## Methods

### NewTemplate

`func NewTemplate(id string, name NullableString, description NullableString, templateType TemplateType, outputFormat OutputFormat, ready bool, document NullableTemplateDocument, parentFolderId NullableString, path string, latestVersion NullableString, versionPublishedAt NullableTime, locked bool, lastChangedAt NullableTime, createdAt time.Time, updatedAt time.Time, pageList NullableTemplatePageList, version NullableString, addSignatureRequestSubmissionIdFooters bool, aiFieldNamingLanguage NullableAiFieldNamingLanguage, allowAdditionalProperties bool, allowSkippingOptionalFields bool, continueBeforeOptionalFields bool, defaultFormMode TemplateFormMode, editableSubmissions bool, embedDomains []string, embedEditAllowSettings bool, embedEditAllowVersioning bool, embedEditAllowDocumentReplacement bool, encryptPdfs bool, hasEncryptPdfsPassword bool, expireSubmissions bool, expireAfter int32, expirationInterval ExpirationInterval, mergeAuditTrailPdf bool, parseDatesUsingTemplateDateFormat bool, publicSubmissions bool, publicWebForm bool, redirectUrl NullableString, signatureRequestDisclosureUrl NullableString, signatureRequestEmailAttachments NullableSignatureRequestEmailAttachments, signatureRequestFromAddress NullableString, signatureRequestIncludeSigningToken bool, signatureRequestFromName NullableString, signatureRequestNotificationEmails []string, signatureRequestReplyTo NullableString, signatureRequestSigningUrl NullableString, successTitle NullableString, successMessage NullableString, showFillAgainButton bool, formSectionsInOrder bool, lastChangedBy NullableTemplateActor, defaults TemplateDefaults, fieldDependencies []TemplateFieldDependency, fieldGroups []FieldGroup, formSections []TemplateFormSection, signerRoles []TemplateSignerRole, signatureRequestCc []string, predefinedFields []PredefinedField, predefinedFieldsSampleData map[string]interface{}, html NullableString, scss NullableString, headerHtml NullableString, footerHtml NullableString, htmlEngineOptions NullableHtmlEngineOptions, htmlEscapeData NullableBool, markdown NullableBool, htmlEngine NullableTemplateHTMLEngine, layout map[string]interface{}, embedEditToken NullableString, versions []TemplateVersion, overrideAccountExpiry bool, singleUse bool, ) *Template`

NewTemplate instantiates a new Template object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTemplateWithDefaults

`func NewTemplateWithDefaults() *Template`

NewTemplateWithDefaults instantiates a new Template object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Template) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Template) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Template) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *Template) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Template) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Template) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *Template) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *Template) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetDescription

`func (o *Template) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Template) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Template) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *Template) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *Template) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetTemplateType

`func (o *Template) GetTemplateType() TemplateType`

GetTemplateType returns the TemplateType field if non-nil, zero value otherwise.

### GetTemplateTypeOk

`func (o *Template) GetTemplateTypeOk() (*TemplateType, bool)`

GetTemplateTypeOk returns a tuple with the TemplateType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateType

`func (o *Template) SetTemplateType(v TemplateType)`

SetTemplateType sets TemplateType field to given value.


### GetOutputFormat

`func (o *Template) GetOutputFormat() OutputFormat`

GetOutputFormat returns the OutputFormat field if non-nil, zero value otherwise.

### GetOutputFormatOk

`func (o *Template) GetOutputFormatOk() (*OutputFormat, bool)`

GetOutputFormatOk returns a tuple with the OutputFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputFormat

`func (o *Template) SetOutputFormat(v OutputFormat)`

SetOutputFormat sets OutputFormat field to given value.


### GetReady

`func (o *Template) GetReady() bool`

GetReady returns the Ready field if non-nil, zero value otherwise.

### GetReadyOk

`func (o *Template) GetReadyOk() (*bool, bool)`

GetReadyOk returns a tuple with the Ready field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReady

`func (o *Template) SetReady(v bool)`

SetReady sets Ready field to given value.


### GetDocument

`func (o *Template) GetDocument() TemplateDocument`

GetDocument returns the Document field if non-nil, zero value otherwise.

### GetDocumentOk

`func (o *Template) GetDocumentOk() (*TemplateDocument, bool)`

GetDocumentOk returns a tuple with the Document field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocument

`func (o *Template) SetDocument(v TemplateDocument)`

SetDocument sets Document field to given value.


### SetDocumentNil

`func (o *Template) SetDocumentNil(b bool)`

 SetDocumentNil sets the value for Document to be an explicit nil

### UnsetDocument
`func (o *Template) UnsetDocument()`

UnsetDocument ensures that no value is present for Document, not even an explicit nil
### GetParentFolderId

`func (o *Template) GetParentFolderId() string`

GetParentFolderId returns the ParentFolderId field if non-nil, zero value otherwise.

### GetParentFolderIdOk

`func (o *Template) GetParentFolderIdOk() (*string, bool)`

GetParentFolderIdOk returns a tuple with the ParentFolderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentFolderId

`func (o *Template) SetParentFolderId(v string)`

SetParentFolderId sets ParentFolderId field to given value.


### SetParentFolderIdNil

`func (o *Template) SetParentFolderIdNil(b bool)`

 SetParentFolderIdNil sets the value for ParentFolderId to be an explicit nil

### UnsetParentFolderId
`func (o *Template) UnsetParentFolderId()`

UnsetParentFolderId ensures that no value is present for ParentFolderId, not even an explicit nil
### GetPath

`func (o *Template) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *Template) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *Template) SetPath(v string)`

SetPath sets Path field to given value.


### GetLatestVersion

`func (o *Template) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *Template) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *Template) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.


### SetLatestVersionNil

`func (o *Template) SetLatestVersionNil(b bool)`

 SetLatestVersionNil sets the value for LatestVersion to be an explicit nil

### UnsetLatestVersion
`func (o *Template) UnsetLatestVersion()`

UnsetLatestVersion ensures that no value is present for LatestVersion, not even an explicit nil
### GetVersionPublishedAt

`func (o *Template) GetVersionPublishedAt() time.Time`

GetVersionPublishedAt returns the VersionPublishedAt field if non-nil, zero value otherwise.

### GetVersionPublishedAtOk

`func (o *Template) GetVersionPublishedAtOk() (*time.Time, bool)`

GetVersionPublishedAtOk returns a tuple with the VersionPublishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionPublishedAt

`func (o *Template) SetVersionPublishedAt(v time.Time)`

SetVersionPublishedAt sets VersionPublishedAt field to given value.


### SetVersionPublishedAtNil

`func (o *Template) SetVersionPublishedAtNil(b bool)`

 SetVersionPublishedAtNil sets the value for VersionPublishedAt to be an explicit nil

### UnsetVersionPublishedAt
`func (o *Template) UnsetVersionPublishedAt()`

UnsetVersionPublishedAt ensures that no value is present for VersionPublishedAt, not even an explicit nil
### GetLocked

`func (o *Template) GetLocked() bool`

GetLocked returns the Locked field if non-nil, zero value otherwise.

### GetLockedOk

`func (o *Template) GetLockedOk() (*bool, bool)`

GetLockedOk returns a tuple with the Locked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocked

`func (o *Template) SetLocked(v bool)`

SetLocked sets Locked field to given value.


### GetLastChangedAt

`func (o *Template) GetLastChangedAt() time.Time`

GetLastChangedAt returns the LastChangedAt field if non-nil, zero value otherwise.

### GetLastChangedAtOk

`func (o *Template) GetLastChangedAtOk() (*time.Time, bool)`

GetLastChangedAtOk returns a tuple with the LastChangedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastChangedAt

`func (o *Template) SetLastChangedAt(v time.Time)`

SetLastChangedAt sets LastChangedAt field to given value.


### SetLastChangedAtNil

`func (o *Template) SetLastChangedAtNil(b bool)`

 SetLastChangedAtNil sets the value for LastChangedAt to be an explicit nil

### UnsetLastChangedAt
`func (o *Template) UnsetLastChangedAt()`

UnsetLastChangedAt ensures that no value is present for LastChangedAt, not even an explicit nil
### GetCreatedAt

`func (o *Template) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Template) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Template) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *Template) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Template) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Template) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetPageList

`func (o *Template) GetPageList() TemplatePageList`

GetPageList returns the PageList field if non-nil, zero value otherwise.

### GetPageListOk

`func (o *Template) GetPageListOk() (*TemplatePageList, bool)`

GetPageListOk returns a tuple with the PageList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageList

`func (o *Template) SetPageList(v TemplatePageList)`

SetPageList sets PageList field to given value.


### SetPageListNil

`func (o *Template) SetPageListNil(b bool)`

 SetPageListNil sets the value for PageList to be an explicit nil

### UnsetPageList
`func (o *Template) UnsetPageList()`

UnsetPageList ensures that no value is present for PageList, not even an explicit nil
### GetVersion

`func (o *Template) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *Template) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *Template) SetVersion(v string)`

SetVersion sets Version field to given value.


### SetVersionNil

`func (o *Template) SetVersionNil(b bool)`

 SetVersionNil sets the value for Version to be an explicit nil

### UnsetVersion
`func (o *Template) UnsetVersion()`

UnsetVersion ensures that no value is present for Version, not even an explicit nil
### GetAddSignatureRequestSubmissionIdFooters

`func (o *Template) GetAddSignatureRequestSubmissionIdFooters() bool`

GetAddSignatureRequestSubmissionIdFooters returns the AddSignatureRequestSubmissionIdFooters field if non-nil, zero value otherwise.

### GetAddSignatureRequestSubmissionIdFootersOk

`func (o *Template) GetAddSignatureRequestSubmissionIdFootersOk() (*bool, bool)`

GetAddSignatureRequestSubmissionIdFootersOk returns a tuple with the AddSignatureRequestSubmissionIdFooters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddSignatureRequestSubmissionIdFooters

`func (o *Template) SetAddSignatureRequestSubmissionIdFooters(v bool)`

SetAddSignatureRequestSubmissionIdFooters sets AddSignatureRequestSubmissionIdFooters field to given value.


### GetAiFieldNamingLanguage

`func (o *Template) GetAiFieldNamingLanguage() AiFieldNamingLanguage`

GetAiFieldNamingLanguage returns the AiFieldNamingLanguage field if non-nil, zero value otherwise.

### GetAiFieldNamingLanguageOk

`func (o *Template) GetAiFieldNamingLanguageOk() (*AiFieldNamingLanguage, bool)`

GetAiFieldNamingLanguageOk returns a tuple with the AiFieldNamingLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiFieldNamingLanguage

`func (o *Template) SetAiFieldNamingLanguage(v AiFieldNamingLanguage)`

SetAiFieldNamingLanguage sets AiFieldNamingLanguage field to given value.


### SetAiFieldNamingLanguageNil

`func (o *Template) SetAiFieldNamingLanguageNil(b bool)`

 SetAiFieldNamingLanguageNil sets the value for AiFieldNamingLanguage to be an explicit nil

### UnsetAiFieldNamingLanguage
`func (o *Template) UnsetAiFieldNamingLanguage()`

UnsetAiFieldNamingLanguage ensures that no value is present for AiFieldNamingLanguage, not even an explicit nil
### GetAllowAdditionalProperties

`func (o *Template) GetAllowAdditionalProperties() bool`

GetAllowAdditionalProperties returns the AllowAdditionalProperties field if non-nil, zero value otherwise.

### GetAllowAdditionalPropertiesOk

`func (o *Template) GetAllowAdditionalPropertiesOk() (*bool, bool)`

GetAllowAdditionalPropertiesOk returns a tuple with the AllowAdditionalProperties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowAdditionalProperties

`func (o *Template) SetAllowAdditionalProperties(v bool)`

SetAllowAdditionalProperties sets AllowAdditionalProperties field to given value.


### GetAllowSkippingOptionalFields

`func (o *Template) GetAllowSkippingOptionalFields() bool`

GetAllowSkippingOptionalFields returns the AllowSkippingOptionalFields field if non-nil, zero value otherwise.

### GetAllowSkippingOptionalFieldsOk

`func (o *Template) GetAllowSkippingOptionalFieldsOk() (*bool, bool)`

GetAllowSkippingOptionalFieldsOk returns a tuple with the AllowSkippingOptionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowSkippingOptionalFields

`func (o *Template) SetAllowSkippingOptionalFields(v bool)`

SetAllowSkippingOptionalFields sets AllowSkippingOptionalFields field to given value.


### GetContinueBeforeOptionalFields

`func (o *Template) GetContinueBeforeOptionalFields() bool`

GetContinueBeforeOptionalFields returns the ContinueBeforeOptionalFields field if non-nil, zero value otherwise.

### GetContinueBeforeOptionalFieldsOk

`func (o *Template) GetContinueBeforeOptionalFieldsOk() (*bool, bool)`

GetContinueBeforeOptionalFieldsOk returns a tuple with the ContinueBeforeOptionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContinueBeforeOptionalFields

`func (o *Template) SetContinueBeforeOptionalFields(v bool)`

SetContinueBeforeOptionalFields sets ContinueBeforeOptionalFields field to given value.


### GetDefaultFormMode

`func (o *Template) GetDefaultFormMode() TemplateFormMode`

GetDefaultFormMode returns the DefaultFormMode field if non-nil, zero value otherwise.

### GetDefaultFormModeOk

`func (o *Template) GetDefaultFormModeOk() (*TemplateFormMode, bool)`

GetDefaultFormModeOk returns a tuple with the DefaultFormMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFormMode

`func (o *Template) SetDefaultFormMode(v TemplateFormMode)`

SetDefaultFormMode sets DefaultFormMode field to given value.


### GetEditableSubmissions

`func (o *Template) GetEditableSubmissions() bool`

GetEditableSubmissions returns the EditableSubmissions field if non-nil, zero value otherwise.

### GetEditableSubmissionsOk

`func (o *Template) GetEditableSubmissionsOk() (*bool, bool)`

GetEditableSubmissionsOk returns a tuple with the EditableSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditableSubmissions

`func (o *Template) SetEditableSubmissions(v bool)`

SetEditableSubmissions sets EditableSubmissions field to given value.


### GetEmbedDomains

`func (o *Template) GetEmbedDomains() []string`

GetEmbedDomains returns the EmbedDomains field if non-nil, zero value otherwise.

### GetEmbedDomainsOk

`func (o *Template) GetEmbedDomainsOk() (*[]string, bool)`

GetEmbedDomainsOk returns a tuple with the EmbedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedDomains

`func (o *Template) SetEmbedDomains(v []string)`

SetEmbedDomains sets EmbedDomains field to given value.


### GetEmbedEditAllowSettings

`func (o *Template) GetEmbedEditAllowSettings() bool`

GetEmbedEditAllowSettings returns the EmbedEditAllowSettings field if non-nil, zero value otherwise.

### GetEmbedEditAllowSettingsOk

`func (o *Template) GetEmbedEditAllowSettingsOk() (*bool, bool)`

GetEmbedEditAllowSettingsOk returns a tuple with the EmbedEditAllowSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowSettings

`func (o *Template) SetEmbedEditAllowSettings(v bool)`

SetEmbedEditAllowSettings sets EmbedEditAllowSettings field to given value.


### GetEmbedEditAllowVersioning

`func (o *Template) GetEmbedEditAllowVersioning() bool`

GetEmbedEditAllowVersioning returns the EmbedEditAllowVersioning field if non-nil, zero value otherwise.

### GetEmbedEditAllowVersioningOk

`func (o *Template) GetEmbedEditAllowVersioningOk() (*bool, bool)`

GetEmbedEditAllowVersioningOk returns a tuple with the EmbedEditAllowVersioning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowVersioning

`func (o *Template) SetEmbedEditAllowVersioning(v bool)`

SetEmbedEditAllowVersioning sets EmbedEditAllowVersioning field to given value.


### GetEmbedEditAllowDocumentReplacement

`func (o *Template) GetEmbedEditAllowDocumentReplacement() bool`

GetEmbedEditAllowDocumentReplacement returns the EmbedEditAllowDocumentReplacement field if non-nil, zero value otherwise.

### GetEmbedEditAllowDocumentReplacementOk

`func (o *Template) GetEmbedEditAllowDocumentReplacementOk() (*bool, bool)`

GetEmbedEditAllowDocumentReplacementOk returns a tuple with the EmbedEditAllowDocumentReplacement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditAllowDocumentReplacement

`func (o *Template) SetEmbedEditAllowDocumentReplacement(v bool)`

SetEmbedEditAllowDocumentReplacement sets EmbedEditAllowDocumentReplacement field to given value.


### GetEncryptPdfs

`func (o *Template) GetEncryptPdfs() bool`

GetEncryptPdfs returns the EncryptPdfs field if non-nil, zero value otherwise.

### GetEncryptPdfsOk

`func (o *Template) GetEncryptPdfsOk() (*bool, bool)`

GetEncryptPdfsOk returns a tuple with the EncryptPdfs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptPdfs

`func (o *Template) SetEncryptPdfs(v bool)`

SetEncryptPdfs sets EncryptPdfs field to given value.


### GetHasEncryptPdfsPassword

`func (o *Template) GetHasEncryptPdfsPassword() bool`

GetHasEncryptPdfsPassword returns the HasEncryptPdfsPassword field if non-nil, zero value otherwise.

### GetHasEncryptPdfsPasswordOk

`func (o *Template) GetHasEncryptPdfsPasswordOk() (*bool, bool)`

GetHasEncryptPdfsPasswordOk returns a tuple with the HasEncryptPdfsPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasEncryptPdfsPassword

`func (o *Template) SetHasEncryptPdfsPassword(v bool)`

SetHasEncryptPdfsPassword sets HasEncryptPdfsPassword field to given value.


### GetExpireSubmissions

`func (o *Template) GetExpireSubmissions() bool`

GetExpireSubmissions returns the ExpireSubmissions field if non-nil, zero value otherwise.

### GetExpireSubmissionsOk

`func (o *Template) GetExpireSubmissionsOk() (*bool, bool)`

GetExpireSubmissionsOk returns a tuple with the ExpireSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireSubmissions

`func (o *Template) SetExpireSubmissions(v bool)`

SetExpireSubmissions sets ExpireSubmissions field to given value.


### GetExpireAfter

`func (o *Template) GetExpireAfter() int32`

GetExpireAfter returns the ExpireAfter field if non-nil, zero value otherwise.

### GetExpireAfterOk

`func (o *Template) GetExpireAfterOk() (*int32, bool)`

GetExpireAfterOk returns a tuple with the ExpireAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireAfter

`func (o *Template) SetExpireAfter(v int32)`

SetExpireAfter sets ExpireAfter field to given value.


### GetExpirationInterval

`func (o *Template) GetExpirationInterval() ExpirationInterval`

GetExpirationInterval returns the ExpirationInterval field if non-nil, zero value otherwise.

### GetExpirationIntervalOk

`func (o *Template) GetExpirationIntervalOk() (*ExpirationInterval, bool)`

GetExpirationIntervalOk returns a tuple with the ExpirationInterval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationInterval

`func (o *Template) SetExpirationInterval(v ExpirationInterval)`

SetExpirationInterval sets ExpirationInterval field to given value.


### GetMergeAuditTrailPdf

`func (o *Template) GetMergeAuditTrailPdf() bool`

GetMergeAuditTrailPdf returns the MergeAuditTrailPdf field if non-nil, zero value otherwise.

### GetMergeAuditTrailPdfOk

`func (o *Template) GetMergeAuditTrailPdfOk() (*bool, bool)`

GetMergeAuditTrailPdfOk returns a tuple with the MergeAuditTrailPdf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMergeAuditTrailPdf

`func (o *Template) SetMergeAuditTrailPdf(v bool)`

SetMergeAuditTrailPdf sets MergeAuditTrailPdf field to given value.


### GetParseDatesUsingTemplateDateFormat

`func (o *Template) GetParseDatesUsingTemplateDateFormat() bool`

GetParseDatesUsingTemplateDateFormat returns the ParseDatesUsingTemplateDateFormat field if non-nil, zero value otherwise.

### GetParseDatesUsingTemplateDateFormatOk

`func (o *Template) GetParseDatesUsingTemplateDateFormatOk() (*bool, bool)`

GetParseDatesUsingTemplateDateFormatOk returns a tuple with the ParseDatesUsingTemplateDateFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParseDatesUsingTemplateDateFormat

`func (o *Template) SetParseDatesUsingTemplateDateFormat(v bool)`

SetParseDatesUsingTemplateDateFormat sets ParseDatesUsingTemplateDateFormat field to given value.


### GetPublicSubmissions

`func (o *Template) GetPublicSubmissions() bool`

GetPublicSubmissions returns the PublicSubmissions field if non-nil, zero value otherwise.

### GetPublicSubmissionsOk

`func (o *Template) GetPublicSubmissionsOk() (*bool, bool)`

GetPublicSubmissionsOk returns a tuple with the PublicSubmissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicSubmissions

`func (o *Template) SetPublicSubmissions(v bool)`

SetPublicSubmissions sets PublicSubmissions field to given value.


### GetPublicWebForm

`func (o *Template) GetPublicWebForm() bool`

GetPublicWebForm returns the PublicWebForm field if non-nil, zero value otherwise.

### GetPublicWebFormOk

`func (o *Template) GetPublicWebFormOk() (*bool, bool)`

GetPublicWebFormOk returns a tuple with the PublicWebForm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicWebForm

`func (o *Template) SetPublicWebForm(v bool)`

SetPublicWebForm sets PublicWebForm field to given value.


### GetRedirectUrl

`func (o *Template) GetRedirectUrl() string`

GetRedirectUrl returns the RedirectUrl field if non-nil, zero value otherwise.

### GetRedirectUrlOk

`func (o *Template) GetRedirectUrlOk() (*string, bool)`

GetRedirectUrlOk returns a tuple with the RedirectUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUrl

`func (o *Template) SetRedirectUrl(v string)`

SetRedirectUrl sets RedirectUrl field to given value.


### SetRedirectUrlNil

`func (o *Template) SetRedirectUrlNil(b bool)`

 SetRedirectUrlNil sets the value for RedirectUrl to be an explicit nil

### UnsetRedirectUrl
`func (o *Template) UnsetRedirectUrl()`

UnsetRedirectUrl ensures that no value is present for RedirectUrl, not even an explicit nil
### GetSignatureRequestDisclosureUrl

`func (o *Template) GetSignatureRequestDisclosureUrl() string`

GetSignatureRequestDisclosureUrl returns the SignatureRequestDisclosureUrl field if non-nil, zero value otherwise.

### GetSignatureRequestDisclosureUrlOk

`func (o *Template) GetSignatureRequestDisclosureUrlOk() (*string, bool)`

GetSignatureRequestDisclosureUrlOk returns a tuple with the SignatureRequestDisclosureUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestDisclosureUrl

`func (o *Template) SetSignatureRequestDisclosureUrl(v string)`

SetSignatureRequestDisclosureUrl sets SignatureRequestDisclosureUrl field to given value.


### SetSignatureRequestDisclosureUrlNil

`func (o *Template) SetSignatureRequestDisclosureUrlNil(b bool)`

 SetSignatureRequestDisclosureUrlNil sets the value for SignatureRequestDisclosureUrl to be an explicit nil

### UnsetSignatureRequestDisclosureUrl
`func (o *Template) UnsetSignatureRequestDisclosureUrl()`

UnsetSignatureRequestDisclosureUrl ensures that no value is present for SignatureRequestDisclosureUrl, not even an explicit nil
### GetSignatureRequestEmailAttachments

`func (o *Template) GetSignatureRequestEmailAttachments() SignatureRequestEmailAttachments`

GetSignatureRequestEmailAttachments returns the SignatureRequestEmailAttachments field if non-nil, zero value otherwise.

### GetSignatureRequestEmailAttachmentsOk

`func (o *Template) GetSignatureRequestEmailAttachmentsOk() (*SignatureRequestEmailAttachments, bool)`

GetSignatureRequestEmailAttachmentsOk returns a tuple with the SignatureRequestEmailAttachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestEmailAttachments

`func (o *Template) SetSignatureRequestEmailAttachments(v SignatureRequestEmailAttachments)`

SetSignatureRequestEmailAttachments sets SignatureRequestEmailAttachments field to given value.


### SetSignatureRequestEmailAttachmentsNil

`func (o *Template) SetSignatureRequestEmailAttachmentsNil(b bool)`

 SetSignatureRequestEmailAttachmentsNil sets the value for SignatureRequestEmailAttachments to be an explicit nil

### UnsetSignatureRequestEmailAttachments
`func (o *Template) UnsetSignatureRequestEmailAttachments()`

UnsetSignatureRequestEmailAttachments ensures that no value is present for SignatureRequestEmailAttachments, not even an explicit nil
### GetSignatureRequestFromAddress

`func (o *Template) GetSignatureRequestFromAddress() string`

GetSignatureRequestFromAddress returns the SignatureRequestFromAddress field if non-nil, zero value otherwise.

### GetSignatureRequestFromAddressOk

`func (o *Template) GetSignatureRequestFromAddressOk() (*string, bool)`

GetSignatureRequestFromAddressOk returns a tuple with the SignatureRequestFromAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestFromAddress

`func (o *Template) SetSignatureRequestFromAddress(v string)`

SetSignatureRequestFromAddress sets SignatureRequestFromAddress field to given value.


### SetSignatureRequestFromAddressNil

`func (o *Template) SetSignatureRequestFromAddressNil(b bool)`

 SetSignatureRequestFromAddressNil sets the value for SignatureRequestFromAddress to be an explicit nil

### UnsetSignatureRequestFromAddress
`func (o *Template) UnsetSignatureRequestFromAddress()`

UnsetSignatureRequestFromAddress ensures that no value is present for SignatureRequestFromAddress, not even an explicit nil
### GetSignatureRequestIncludeSigningToken

`func (o *Template) GetSignatureRequestIncludeSigningToken() bool`

GetSignatureRequestIncludeSigningToken returns the SignatureRequestIncludeSigningToken field if non-nil, zero value otherwise.

### GetSignatureRequestIncludeSigningTokenOk

`func (o *Template) GetSignatureRequestIncludeSigningTokenOk() (*bool, bool)`

GetSignatureRequestIncludeSigningTokenOk returns a tuple with the SignatureRequestIncludeSigningToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestIncludeSigningToken

`func (o *Template) SetSignatureRequestIncludeSigningToken(v bool)`

SetSignatureRequestIncludeSigningToken sets SignatureRequestIncludeSigningToken field to given value.


### GetSignatureRequestFromName

`func (o *Template) GetSignatureRequestFromName() string`

GetSignatureRequestFromName returns the SignatureRequestFromName field if non-nil, zero value otherwise.

### GetSignatureRequestFromNameOk

`func (o *Template) GetSignatureRequestFromNameOk() (*string, bool)`

GetSignatureRequestFromNameOk returns a tuple with the SignatureRequestFromName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestFromName

`func (o *Template) SetSignatureRequestFromName(v string)`

SetSignatureRequestFromName sets SignatureRequestFromName field to given value.


### SetSignatureRequestFromNameNil

`func (o *Template) SetSignatureRequestFromNameNil(b bool)`

 SetSignatureRequestFromNameNil sets the value for SignatureRequestFromName to be an explicit nil

### UnsetSignatureRequestFromName
`func (o *Template) UnsetSignatureRequestFromName()`

UnsetSignatureRequestFromName ensures that no value is present for SignatureRequestFromName, not even an explicit nil
### GetSignatureRequestNotificationEmails

`func (o *Template) GetSignatureRequestNotificationEmails() []string`

GetSignatureRequestNotificationEmails returns the SignatureRequestNotificationEmails field if non-nil, zero value otherwise.

### GetSignatureRequestNotificationEmailsOk

`func (o *Template) GetSignatureRequestNotificationEmailsOk() (*[]string, bool)`

GetSignatureRequestNotificationEmailsOk returns a tuple with the SignatureRequestNotificationEmails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestNotificationEmails

`func (o *Template) SetSignatureRequestNotificationEmails(v []string)`

SetSignatureRequestNotificationEmails sets SignatureRequestNotificationEmails field to given value.


### GetSignatureRequestReplyTo

`func (o *Template) GetSignatureRequestReplyTo() string`

GetSignatureRequestReplyTo returns the SignatureRequestReplyTo field if non-nil, zero value otherwise.

### GetSignatureRequestReplyToOk

`func (o *Template) GetSignatureRequestReplyToOk() (*string, bool)`

GetSignatureRequestReplyToOk returns a tuple with the SignatureRequestReplyTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestReplyTo

`func (o *Template) SetSignatureRequestReplyTo(v string)`

SetSignatureRequestReplyTo sets SignatureRequestReplyTo field to given value.


### SetSignatureRequestReplyToNil

`func (o *Template) SetSignatureRequestReplyToNil(b bool)`

 SetSignatureRequestReplyToNil sets the value for SignatureRequestReplyTo to be an explicit nil

### UnsetSignatureRequestReplyTo
`func (o *Template) UnsetSignatureRequestReplyTo()`

UnsetSignatureRequestReplyTo ensures that no value is present for SignatureRequestReplyTo, not even an explicit nil
### GetSignatureRequestSigningUrl

`func (o *Template) GetSignatureRequestSigningUrl() string`

GetSignatureRequestSigningUrl returns the SignatureRequestSigningUrl field if non-nil, zero value otherwise.

### GetSignatureRequestSigningUrlOk

`func (o *Template) GetSignatureRequestSigningUrlOk() (*string, bool)`

GetSignatureRequestSigningUrlOk returns a tuple with the SignatureRequestSigningUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestSigningUrl

`func (o *Template) SetSignatureRequestSigningUrl(v string)`

SetSignatureRequestSigningUrl sets SignatureRequestSigningUrl field to given value.


### SetSignatureRequestSigningUrlNil

`func (o *Template) SetSignatureRequestSigningUrlNil(b bool)`

 SetSignatureRequestSigningUrlNil sets the value for SignatureRequestSigningUrl to be an explicit nil

### UnsetSignatureRequestSigningUrl
`func (o *Template) UnsetSignatureRequestSigningUrl()`

UnsetSignatureRequestSigningUrl ensures that no value is present for SignatureRequestSigningUrl, not even an explicit nil
### GetSuccessTitle

`func (o *Template) GetSuccessTitle() string`

GetSuccessTitle returns the SuccessTitle field if non-nil, zero value otherwise.

### GetSuccessTitleOk

`func (o *Template) GetSuccessTitleOk() (*string, bool)`

GetSuccessTitleOk returns a tuple with the SuccessTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessTitle

`func (o *Template) SetSuccessTitle(v string)`

SetSuccessTitle sets SuccessTitle field to given value.


### SetSuccessTitleNil

`func (o *Template) SetSuccessTitleNil(b bool)`

 SetSuccessTitleNil sets the value for SuccessTitle to be an explicit nil

### UnsetSuccessTitle
`func (o *Template) UnsetSuccessTitle()`

UnsetSuccessTitle ensures that no value is present for SuccessTitle, not even an explicit nil
### GetSuccessMessage

`func (o *Template) GetSuccessMessage() string`

GetSuccessMessage returns the SuccessMessage field if non-nil, zero value otherwise.

### GetSuccessMessageOk

`func (o *Template) GetSuccessMessageOk() (*string, bool)`

GetSuccessMessageOk returns a tuple with the SuccessMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessMessage

`func (o *Template) SetSuccessMessage(v string)`

SetSuccessMessage sets SuccessMessage field to given value.


### SetSuccessMessageNil

`func (o *Template) SetSuccessMessageNil(b bool)`

 SetSuccessMessageNil sets the value for SuccessMessage to be an explicit nil

### UnsetSuccessMessage
`func (o *Template) UnsetSuccessMessage()`

UnsetSuccessMessage ensures that no value is present for SuccessMessage, not even an explicit nil
### GetShowFillAgainButton

`func (o *Template) GetShowFillAgainButton() bool`

GetShowFillAgainButton returns the ShowFillAgainButton field if non-nil, zero value otherwise.

### GetShowFillAgainButtonOk

`func (o *Template) GetShowFillAgainButtonOk() (*bool, bool)`

GetShowFillAgainButtonOk returns a tuple with the ShowFillAgainButton field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowFillAgainButton

`func (o *Template) SetShowFillAgainButton(v bool)`

SetShowFillAgainButton sets ShowFillAgainButton field to given value.


### GetFormSectionsInOrder

`func (o *Template) GetFormSectionsInOrder() bool`

GetFormSectionsInOrder returns the FormSectionsInOrder field if non-nil, zero value otherwise.

### GetFormSectionsInOrderOk

`func (o *Template) GetFormSectionsInOrderOk() (*bool, bool)`

GetFormSectionsInOrderOk returns a tuple with the FormSectionsInOrder field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSectionsInOrder

`func (o *Template) SetFormSectionsInOrder(v bool)`

SetFormSectionsInOrder sets FormSectionsInOrder field to given value.


### GetLastChangedBy

`func (o *Template) GetLastChangedBy() TemplateActor`

GetLastChangedBy returns the LastChangedBy field if non-nil, zero value otherwise.

### GetLastChangedByOk

`func (o *Template) GetLastChangedByOk() (*TemplateActor, bool)`

GetLastChangedByOk returns a tuple with the LastChangedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastChangedBy

`func (o *Template) SetLastChangedBy(v TemplateActor)`

SetLastChangedBy sets LastChangedBy field to given value.


### SetLastChangedByNil

`func (o *Template) SetLastChangedByNil(b bool)`

 SetLastChangedByNil sets the value for LastChangedBy to be an explicit nil

### UnsetLastChangedBy
`func (o *Template) UnsetLastChangedBy()`

UnsetLastChangedBy ensures that no value is present for LastChangedBy, not even an explicit nil
### GetDefaults

`func (o *Template) GetDefaults() TemplateDefaults`

GetDefaults returns the Defaults field if non-nil, zero value otherwise.

### GetDefaultsOk

`func (o *Template) GetDefaultsOk() (*TemplateDefaults, bool)`

GetDefaultsOk returns a tuple with the Defaults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaults

`func (o *Template) SetDefaults(v TemplateDefaults)`

SetDefaults sets Defaults field to given value.


### GetFieldDependencies

`func (o *Template) GetFieldDependencies() []TemplateFieldDependency`

GetFieldDependencies returns the FieldDependencies field if non-nil, zero value otherwise.

### GetFieldDependenciesOk

`func (o *Template) GetFieldDependenciesOk() (*[]TemplateFieldDependency, bool)`

GetFieldDependenciesOk returns a tuple with the FieldDependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldDependencies

`func (o *Template) SetFieldDependencies(v []TemplateFieldDependency)`

SetFieldDependencies sets FieldDependencies field to given value.


### GetFieldGroups

`func (o *Template) GetFieldGroups() []FieldGroup`

GetFieldGroups returns the FieldGroups field if non-nil, zero value otherwise.

### GetFieldGroupsOk

`func (o *Template) GetFieldGroupsOk() (*[]FieldGroup, bool)`

GetFieldGroupsOk returns a tuple with the FieldGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldGroups

`func (o *Template) SetFieldGroups(v []FieldGroup)`

SetFieldGroups sets FieldGroups field to given value.


### GetFormSections

`func (o *Template) GetFormSections() []TemplateFormSection`

GetFormSections returns the FormSections field if non-nil, zero value otherwise.

### GetFormSectionsOk

`func (o *Template) GetFormSectionsOk() (*[]TemplateFormSection, bool)`

GetFormSectionsOk returns a tuple with the FormSections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSections

`func (o *Template) SetFormSections(v []TemplateFormSection)`

SetFormSections sets FormSections field to given value.


### GetSignerRoles

`func (o *Template) GetSignerRoles() []TemplateSignerRole`

GetSignerRoles returns the SignerRoles field if non-nil, zero value otherwise.

### GetSignerRolesOk

`func (o *Template) GetSignerRolesOk() (*[]TemplateSignerRole, bool)`

GetSignerRolesOk returns a tuple with the SignerRoles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignerRoles

`func (o *Template) SetSignerRoles(v []TemplateSignerRole)`

SetSignerRoles sets SignerRoles field to given value.


### GetSignatureRequestCc

`func (o *Template) GetSignatureRequestCc() []string`

GetSignatureRequestCc returns the SignatureRequestCc field if non-nil, zero value otherwise.

### GetSignatureRequestCcOk

`func (o *Template) GetSignatureRequestCcOk() (*[]string, bool)`

GetSignatureRequestCcOk returns a tuple with the SignatureRequestCc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignatureRequestCc

`func (o *Template) SetSignatureRequestCc(v []string)`

SetSignatureRequestCc sets SignatureRequestCc field to given value.


### GetPredefinedFields

`func (o *Template) GetPredefinedFields() []PredefinedField`

GetPredefinedFields returns the PredefinedFields field if non-nil, zero value otherwise.

### GetPredefinedFieldsOk

`func (o *Template) GetPredefinedFieldsOk() (*[]PredefinedField, bool)`

GetPredefinedFieldsOk returns a tuple with the PredefinedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredefinedFields

`func (o *Template) SetPredefinedFields(v []PredefinedField)`

SetPredefinedFields sets PredefinedFields field to given value.


### GetPredefinedFieldsSampleData

`func (o *Template) GetPredefinedFieldsSampleData() map[string]interface{}`

GetPredefinedFieldsSampleData returns the PredefinedFieldsSampleData field if non-nil, zero value otherwise.

### GetPredefinedFieldsSampleDataOk

`func (o *Template) GetPredefinedFieldsSampleDataOk() (*map[string]interface{}, bool)`

GetPredefinedFieldsSampleDataOk returns a tuple with the PredefinedFieldsSampleData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredefinedFieldsSampleData

`func (o *Template) SetPredefinedFieldsSampleData(v map[string]interface{})`

SetPredefinedFieldsSampleData sets PredefinedFieldsSampleData field to given value.


### SetPredefinedFieldsSampleDataNil

`func (o *Template) SetPredefinedFieldsSampleDataNil(b bool)`

 SetPredefinedFieldsSampleDataNil sets the value for PredefinedFieldsSampleData to be an explicit nil

### UnsetPredefinedFieldsSampleData
`func (o *Template) UnsetPredefinedFieldsSampleData()`

UnsetPredefinedFieldsSampleData ensures that no value is present for PredefinedFieldsSampleData, not even an explicit nil
### GetHtml

`func (o *Template) GetHtml() string`

GetHtml returns the Html field if non-nil, zero value otherwise.

### GetHtmlOk

`func (o *Template) GetHtmlOk() (*string, bool)`

GetHtmlOk returns a tuple with the Html field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtml

`func (o *Template) SetHtml(v string)`

SetHtml sets Html field to given value.


### SetHtmlNil

`func (o *Template) SetHtmlNil(b bool)`

 SetHtmlNil sets the value for Html to be an explicit nil

### UnsetHtml
`func (o *Template) UnsetHtml()`

UnsetHtml ensures that no value is present for Html, not even an explicit nil
### GetScss

`func (o *Template) GetScss() string`

GetScss returns the Scss field if non-nil, zero value otherwise.

### GetScssOk

`func (o *Template) GetScssOk() (*string, bool)`

GetScssOk returns a tuple with the Scss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScss

`func (o *Template) SetScss(v string)`

SetScss sets Scss field to given value.


### SetScssNil

`func (o *Template) SetScssNil(b bool)`

 SetScssNil sets the value for Scss to be an explicit nil

### UnsetScss
`func (o *Template) UnsetScss()`

UnsetScss ensures that no value is present for Scss, not even an explicit nil
### GetHeaderHtml

`func (o *Template) GetHeaderHtml() string`

GetHeaderHtml returns the HeaderHtml field if non-nil, zero value otherwise.

### GetHeaderHtmlOk

`func (o *Template) GetHeaderHtmlOk() (*string, bool)`

GetHeaderHtmlOk returns a tuple with the HeaderHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHtml

`func (o *Template) SetHeaderHtml(v string)`

SetHeaderHtml sets HeaderHtml field to given value.


### SetHeaderHtmlNil

`func (o *Template) SetHeaderHtmlNil(b bool)`

 SetHeaderHtmlNil sets the value for HeaderHtml to be an explicit nil

### UnsetHeaderHtml
`func (o *Template) UnsetHeaderHtml()`

UnsetHeaderHtml ensures that no value is present for HeaderHtml, not even an explicit nil
### GetFooterHtml

`func (o *Template) GetFooterHtml() string`

GetFooterHtml returns the FooterHtml field if non-nil, zero value otherwise.

### GetFooterHtmlOk

`func (o *Template) GetFooterHtmlOk() (*string, bool)`

GetFooterHtmlOk returns a tuple with the FooterHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFooterHtml

`func (o *Template) SetFooterHtml(v string)`

SetFooterHtml sets FooterHtml field to given value.


### SetFooterHtmlNil

`func (o *Template) SetFooterHtmlNil(b bool)`

 SetFooterHtmlNil sets the value for FooterHtml to be an explicit nil

### UnsetFooterHtml
`func (o *Template) UnsetFooterHtml()`

UnsetFooterHtml ensures that no value is present for FooterHtml, not even an explicit nil
### GetHtmlEngineOptions

`func (o *Template) GetHtmlEngineOptions() HtmlEngineOptions`

GetHtmlEngineOptions returns the HtmlEngineOptions field if non-nil, zero value otherwise.

### GetHtmlEngineOptionsOk

`func (o *Template) GetHtmlEngineOptionsOk() (*HtmlEngineOptions, bool)`

GetHtmlEngineOptionsOk returns a tuple with the HtmlEngineOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEngineOptions

`func (o *Template) SetHtmlEngineOptions(v HtmlEngineOptions)`

SetHtmlEngineOptions sets HtmlEngineOptions field to given value.


### SetHtmlEngineOptionsNil

`func (o *Template) SetHtmlEngineOptionsNil(b bool)`

 SetHtmlEngineOptionsNil sets the value for HtmlEngineOptions to be an explicit nil

### UnsetHtmlEngineOptions
`func (o *Template) UnsetHtmlEngineOptions()`

UnsetHtmlEngineOptions ensures that no value is present for HtmlEngineOptions, not even an explicit nil
### GetHtmlEscapeData

`func (o *Template) GetHtmlEscapeData() bool`

GetHtmlEscapeData returns the HtmlEscapeData field if non-nil, zero value otherwise.

### GetHtmlEscapeDataOk

`func (o *Template) GetHtmlEscapeDataOk() (*bool, bool)`

GetHtmlEscapeDataOk returns a tuple with the HtmlEscapeData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEscapeData

`func (o *Template) SetHtmlEscapeData(v bool)`

SetHtmlEscapeData sets HtmlEscapeData field to given value.


### SetHtmlEscapeDataNil

`func (o *Template) SetHtmlEscapeDataNil(b bool)`

 SetHtmlEscapeDataNil sets the value for HtmlEscapeData to be an explicit nil

### UnsetHtmlEscapeData
`func (o *Template) UnsetHtmlEscapeData()`

UnsetHtmlEscapeData ensures that no value is present for HtmlEscapeData, not even an explicit nil
### GetMarkdown

`func (o *Template) GetMarkdown() bool`

GetMarkdown returns the Markdown field if non-nil, zero value otherwise.

### GetMarkdownOk

`func (o *Template) GetMarkdownOk() (*bool, bool)`

GetMarkdownOk returns a tuple with the Markdown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkdown

`func (o *Template) SetMarkdown(v bool)`

SetMarkdown sets Markdown field to given value.


### SetMarkdownNil

`func (o *Template) SetMarkdownNil(b bool)`

 SetMarkdownNil sets the value for Markdown to be an explicit nil

### UnsetMarkdown
`func (o *Template) UnsetMarkdown()`

UnsetMarkdown ensures that no value is present for Markdown, not even an explicit nil
### GetHtmlEngine

`func (o *Template) GetHtmlEngine() TemplateHTMLEngine`

GetHtmlEngine returns the HtmlEngine field if non-nil, zero value otherwise.

### GetHtmlEngineOk

`func (o *Template) GetHtmlEngineOk() (*TemplateHTMLEngine, bool)`

GetHtmlEngineOk returns a tuple with the HtmlEngine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlEngine

`func (o *Template) SetHtmlEngine(v TemplateHTMLEngine)`

SetHtmlEngine sets HtmlEngine field to given value.


### SetHtmlEngineNil

`func (o *Template) SetHtmlEngineNil(b bool)`

 SetHtmlEngineNil sets the value for HtmlEngine to be an explicit nil

### UnsetHtmlEngine
`func (o *Template) UnsetHtmlEngine()`

UnsetHtmlEngine ensures that no value is present for HtmlEngine, not even an explicit nil
### GetLayout

`func (o *Template) GetLayout() map[string]interface{}`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *Template) GetLayoutOk() (*map[string]interface{}, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *Template) SetLayout(v map[string]interface{})`

SetLayout sets Layout field to given value.


### SetLayoutNil

`func (o *Template) SetLayoutNil(b bool)`

 SetLayoutNil sets the value for Layout to be an explicit nil

### UnsetLayout
`func (o *Template) UnsetLayout()`

UnsetLayout ensures that no value is present for Layout, not even an explicit nil
### GetEmbedEditToken

`func (o *Template) GetEmbedEditToken() string`

GetEmbedEditToken returns the EmbedEditToken field if non-nil, zero value otherwise.

### GetEmbedEditTokenOk

`func (o *Template) GetEmbedEditTokenOk() (*string, bool)`

GetEmbedEditTokenOk returns a tuple with the EmbedEditToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedEditToken

`func (o *Template) SetEmbedEditToken(v string)`

SetEmbedEditToken sets EmbedEditToken field to given value.


### SetEmbedEditTokenNil

`func (o *Template) SetEmbedEditTokenNil(b bool)`

 SetEmbedEditTokenNil sets the value for EmbedEditToken to be an explicit nil

### UnsetEmbedEditToken
`func (o *Template) UnsetEmbedEditToken()`

UnsetEmbedEditToken ensures that no value is present for EmbedEditToken, not even an explicit nil
### GetVersions

`func (o *Template) GetVersions() []TemplateVersion`

GetVersions returns the Versions field if non-nil, zero value otherwise.

### GetVersionsOk

`func (o *Template) GetVersionsOk() (*[]TemplateVersion, bool)`

GetVersionsOk returns a tuple with the Versions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersions

`func (o *Template) SetVersions(v []TemplateVersion)`

SetVersions sets Versions field to given value.


### GetOverrideAccountExpiry

`func (o *Template) GetOverrideAccountExpiry() bool`

GetOverrideAccountExpiry returns the OverrideAccountExpiry field if non-nil, zero value otherwise.

### GetOverrideAccountExpiryOk

`func (o *Template) GetOverrideAccountExpiryOk() (*bool, bool)`

GetOverrideAccountExpiryOk returns a tuple with the OverrideAccountExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideAccountExpiry

`func (o *Template) SetOverrideAccountExpiry(v bool)`

SetOverrideAccountExpiry sets OverrideAccountExpiry field to given value.


### GetSingleUse

`func (o *Template) GetSingleUse() bool`

GetSingleUse returns the SingleUse field if non-nil, zero value otherwise.

### GetSingleUseOk

`func (o *Template) GetSingleUseOk() (*bool, bool)`

GetSingleUseOk returns a tuple with the SingleUse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSingleUse

`func (o *Template) SetSingleUse(v bool)`

SetSingleUse sets SingleUse field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


