# \ClientAPI

All URIs are relative to *https://sync.api.docspring.com/api/v2*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddPageNumbers**](ClientAPI.md#AddPageNumbers) | **Post** /jobs/add_page_numbers | Add page numbers
[**AddTemplateFields**](ClientAPI.md#AddTemplateFields) | **Post** /templates/{template_id}/fields | Add fields to a template
[**AskSupportHelp**](ClientAPI.md#AskSupportHelp) | **Post** /support/help | Ask for help
[**CancelSubmission**](ClientAPI.md#CancelSubmission) | **Post** /submissions/{submission_id}/cancel | Cancel a submission's signature requests
[**CompressPdf**](ClientAPI.md#CompressPdf) | **Post** /jobs/compress_pdf | Compress a PDF
[**CopyTemplate**](ClientAPI.md#CopyTemplate) | **Post** /templates/{template_id}/copy | Copy a template
[**CreateAccountEmailAction**](ClientAPI.md#CreateAccountEmailAction) | **Post** /email_actions | Create an account email action
[**CreateAccountSlackNotification**](ClientAPI.md#CreateAccountSlackNotification) | **Post** /slack_notifications | Create an account Slack notification
[**CreateCombinedPdf**](ClientAPI.md#CreateCombinedPdf) | **Post** /combined_pdfs | Combine PDFs
[**CreateCustomFileFromUpload**](ClientAPI.md#CreateCustomFileFromUpload) | **Post** /custom_files | Create a custom file from an upload
[**CreateEmailAction**](ClientAPI.md#CreateEmailAction) | **Post** /templates/{template_id}/email_actions | Create an email action
[**CreateEmailDomain**](ClientAPI.md#CreateEmailDomain) | **Post** /email_domains | Add an email domain
[**CreateFolder**](ClientAPI.md#CreateFolder) | **Post** /folders | Create a folder
[**CreateSignatureRequestEvent**](ClientAPI.md#CreateSignatureRequestEvent) | **Post** /signature_requests/{signature_request_id}/events | Record a signature request event
[**CreateSignatureRequestToken**](ClientAPI.md#CreateSignatureRequestToken) | **Post** /signature_requests/{signature_request_id}/tokens | Create a signature request token
[**CreateSlackNotification**](ClientAPI.md#CreateSlackNotification) | **Post** /templates/{template_id}/slack_notifications | Create a Slack notification
[**CreateSubmission**](ClientAPI.md#CreateSubmission) | **Post** /templates/{template_id}/submissions | Create a submission
[**CreateSubmissionBatch**](ClientAPI.md#CreateSubmissionBatch) | **Post** /submissions/batches | Create a submission batch
[**CreateTemplate**](ClientAPI.md#CreateTemplate) | **Post** /templates | Create a template
[**CreateTemplatePreview**](ClientAPI.md#CreateTemplatePreview) | **Post** /templates/{template_id}/previews | Preview a template with data
[**CreateWebhook**](ClientAPI.md#CreateWebhook) | **Post** /webhooks | Create a webhook
[**DecryptPdf**](ClientAPI.md#DecryptPdf) | **Post** /jobs/decrypt_pdf | Decrypt a PDF
[**DeleteAccountEmailAction**](ClientAPI.md#DeleteAccountEmailAction) | **Delete** /email_actions/{email_action_id} | Delete an account email action
[**DeleteAccountSlackNotification**](ClientAPI.md#DeleteAccountSlackNotification) | **Delete** /slack_notifications/{slack_notification_id} | Delete an account Slack notification
[**DeleteCustomFile**](ClientAPI.md#DeleteCustomFile) | **Delete** /custom_files/{custom_file_id} | Delete a custom file
[**DeleteEmailAction**](ClientAPI.md#DeleteEmailAction) | **Delete** /templates/{template_id}/email_actions/{email_action_id} | Delete an email action
[**DeleteEmailActionCustomization**](ClientAPI.md#DeleteEmailActionCustomization) | **Delete** /templates/{template_id}/email_actions/{email_action_id}/customization | Reset an account email action's customization
[**DeleteEmailDomain**](ClientAPI.md#DeleteEmailDomain) | **Delete** /email_domains/{email_domain_id} | Remove an email domain
[**DeleteFolder**](ClientAPI.md#DeleteFolder) | **Delete** /folders/{folder_id} | Delete a folder
[**DeleteJob**](ClientAPI.md#DeleteJob) | **Delete** /jobs/{job_id} | Delete a job
[**DeleteSlackNotification**](ClientAPI.md#DeleteSlackNotification) | **Delete** /templates/{template_id}/slack_notifications/{slack_notification_id} | Delete a Slack notification
[**DeleteSlackNotificationCustomization**](ClientAPI.md#DeleteSlackNotificationCustomization) | **Delete** /templates/{template_id}/slack_notifications/{slack_notification_id}/customization | Reset an account Slack notification's customization
[**DeleteTemplate**](ClientAPI.md#DeleteTemplate) | **Delete** /templates/{template_id} | Delete a template
[**DeleteWebhook**](ClientAPI.md#DeleteWebhook) | **Delete** /webhooks/{webhook_id} | Delete a webhook
[**EncryptPdf**](ClientAPI.md#EncryptPdf) | **Post** /jobs/encrypt_pdf | Encrypt a PDF
[**ExpireCombinedPdf**](ClientAPI.md#ExpireCombinedPdf) | **Delete** /combined_pdfs/{combined_pdf_id} | Expire a combined PDF
[**ExpireSubmission**](ClientAPI.md#ExpireSubmission) | **Delete** /submissions/{submission_id} | Expire a submission
[**ExtractPages**](ClientAPI.md#ExtractPages) | **Post** /jobs/extract_pages | Extract pages from a PDF
[**FlattenPdf**](ClientAPI.md#FlattenPdf) | **Post** /jobs/flatten_pdf | Flatten a PDF
[**GenerateSubmissionFiles**](ClientAPI.md#GenerateSubmissionFiles) | **Post** /submissions/{submission_id}/generate_files | Generate more files
[**GenerateSubmissionPreview**](ClientAPI.md#GenerateSubmissionPreview) | **Post** /submissions/{submission_id}/generate_preview | Generate a preview PDF
[**GetAccountEmailAction**](ClientAPI.md#GetAccountEmailAction) | **Get** /email_actions/{email_action_id} | Get an account email action
[**GetAccountSlackNotification**](ClientAPI.md#GetAccountSlackNotification) | **Get** /slack_notifications/{slack_notification_id} | Get an account Slack notification
[**GetCombinedPdf**](ClientAPI.md#GetCombinedPdf) | **Get** /combined_pdfs/{combined_pdf_id} | Get a combined PDF
[**GetCustomFile**](ClientAPI.md#GetCustomFile) | **Get** /custom_files/{custom_file_id} | Get a custom file
[**GetEmailAction**](ClientAPI.md#GetEmailAction) | **Get** /templates/{template_id}/email_actions/{email_action_id} | Get an email action
[**GetEmailDomain**](ClientAPI.md#GetEmailDomain) | **Get** /email_domains/{email_domain_id} | Get an email domain
[**GetFolder**](ClientAPI.md#GetFolder) | **Get** /folders/{folder_id} | Get a folder
[**GetJob**](ClientAPI.md#GetJob) | **Get** /jobs/{job_id} | Get a job
[**GetPresignUrl**](ClientAPI.md#GetPresignUrl) | **Get** /uploads/presign | Get a presigned URL to upload a file
[**GetSignatureRequest**](ClientAPI.md#GetSignatureRequest) | **Get** /signature_requests/{signature_request_id} | Get a signature request
[**GetSlackNotification**](ClientAPI.md#GetSlackNotification) | **Get** /templates/{template_id}/slack_notifications/{slack_notification_id} | Get a Slack notification
[**GetSubmission**](ClientAPI.md#GetSubmission) | **Get** /submissions/{submission_id} | Get a submission
[**GetSubmissionBatch**](ClientAPI.md#GetSubmissionBatch) | **Get** /submissions/batches/{submission_batch_id} | Get a batch
[**GetSupportHelp**](ClientAPI.md#GetSupportHelp) | **Get** /support/help/{support_help_id} | Get a help request
[**GetSupportTicket**](ClientAPI.md#GetSupportTicket) | **Get** /support/tickets/{ticket_id} | Get a support ticket
[**GetTemplate**](ClientAPI.md#GetTemplate) | **Get** /templates/{template_id} | Get a template
[**GetTemplateDiff**](ClientAPI.md#GetTemplateDiff) | **Get** /templates/{template_id}/diff | Compare a version of a template with the one before it
[**GetTemplateModelCode**](ClientAPI.md#GetTemplateModelCode) | **Get** /templates/{template_id}/model_code | Generate typed code for a template's submission data
[**GetTemplatePageImages**](ClientAPI.md#GetTemplatePageImages) | **Get** /templates/{template_id}/page_images | Get images of a template's pages
[**GetTemplatePreview**](ClientAPI.md#GetTemplatePreview) | **Get** /templates/{template_id}/previews/{preview_id} | Get a template preview
[**GetTemplateSchema**](ClientAPI.md#GetTemplateSchema) | **Get** /templates/{template_id}/schema | Get the JSON Schema of a template's submission data
[**GetWebhook**](ClientAPI.md#GetWebhook) | **Get** /webhooks/{webhook_id} | Get a webhook
[**HtmlToPdf**](ClientAPI.md#HtmlToPdf) | **Post** /jobs/html_to_pdf | Convert HTML to a PDF
[**ImagesToPdf**](ClientAPI.md#ImagesToPdf) | **Post** /jobs/images_to_pdf | Convert images to a PDF
[**ListAccountEmailActions**](ClientAPI.md#ListAccountEmailActions) | **Get** /email_actions | List account email actions
[**ListAccountSlackNotifications**](ClientAPI.md#ListAccountSlackNotifications) | **Get** /slack_notifications | List account Slack notifications
[**ListCombinedPdfs**](ClientAPI.md#ListCombinedPdfs) | **Get** /combined_pdfs | List combined PDFs
[**ListCustomFiles**](ClientAPI.md#ListCustomFiles) | **Get** /custom_files | List custom files
[**ListEmailActions**](ClientAPI.md#ListEmailActions) | **Get** /templates/{template_id}/email_actions | List email actions
[**ListEmailDomains**](ClientAPI.md#ListEmailDomains) | **Get** /email_domains | List email domains
[**ListFolders**](ClientAPI.md#ListFolders) | **Get** /folders | List folders
[**ListJobs**](ClientAPI.md#ListJobs) | **Get** /jobs | List jobs
[**ListSlackNotifications**](ClientAPI.md#ListSlackNotifications) | **Get** /templates/{template_id}/slack_notifications | List Slack notifications
[**ListSubmissions**](ClientAPI.md#ListSubmissions) | **Get** /submissions | List submissions
[**ListSupportTickets**](ClientAPI.md#ListSupportTickets) | **Get** /support/tickets | List support tickets
[**ListTemplateFields**](ClientAPI.md#ListTemplateFields) | **Get** /templates/{template_id}/fields | List a template's fields
[**ListTemplateSubmissions**](ClientAPI.md#ListTemplateSubmissions) | **Get** /templates/{template_id}/submissions | List a template's submissions
[**ListTemplates**](ClientAPI.md#ListTemplates) | **Get** /templates | List templates
[**ListWebhooks**](ClientAPI.md#ListWebhooks) | **Get** /webhooks | List webhooks
[**MarkdownToPdf**](ClientAPI.md#MarkdownToPdf) | **Post** /jobs/markdown_to_pdf | Convert Markdown to a PDF
[**MoveFolder**](ClientAPI.md#MoveFolder) | **Post** /folders/{folder_id}/move | Move a folder
[**MoveTemplate**](ClientAPI.md#MoveTemplate) | **Post** /templates/{template_id}/move | Move a template to a folder
[**OpenSupportTicket**](ClientAPI.md#OpenSupportTicket) | **Post** /support/tickets | Open a support ticket
[**PdfToImages**](ClientAPI.md#PdfToImages) | **Post** /jobs/pdf_to_images | Render PDF pages as images
[**PdfToText**](ClientAPI.md#PdfToText) | **Post** /jobs/pdf_to_text | Extract text from a PDF
[**PublishTemplateVersion**](ClientAPI.md#PublishTemplateVersion) | **Post** /templates/{template_id}/publish_version | Publish a template version
[**RemoveTemplateFields**](ClientAPI.md#RemoveTemplateFields) | **Post** /templates/{template_id}/fields/remove | Remove fields from a template
[**RenameFolder**](ClientAPI.md#RenameFolder) | **Post** /folders/{folder_id}/rename | Rename a folder
[**ReorderTemplateFields**](ClientAPI.md#ReorderTemplateFields) | **Post** /templates/{template_id}/fields/reorder | Reorder a template's fields
[**ReplyToSupportTicket**](ClientAPI.md#ReplyToSupportTicket) | **Post** /support/tickets/{ticket_id}/replies | Reply to a support ticket
[**RestoreTemplateVersion**](ClientAPI.md#RestoreTemplateVersion) | **Post** /templates/{template_id}/restore_version | Restore a template version
[**RotatePages**](ClientAPI.md#RotatePages) | **Post** /jobs/rotate_pages | Rotate pages
[**SendAccountEmailActionTestEmail**](ClientAPI.md#SendAccountEmailActionTestEmail) | **Post** /email_actions/{email_action_id}/test_email | Send a test email for an account email action
[**SendAccountSlackNotificationTestMessage**](ClientAPI.md#SendAccountSlackNotificationTestMessage) | **Post** /slack_notifications/{slack_notification_id}/test_message | Send a test message for an account Slack notification
[**SendEmailActionTestEmail**](ClientAPI.md#SendEmailActionTestEmail) | **Post** /templates/{template_id}/email_actions/{email_action_id}/test_email | Send a test email
[**SendSignatureRequest**](ClientAPI.md#SendSignatureRequest) | **Post** /signature_requests/{signature_request_id}/send | Send a signature request
[**SendSlackNotificationTestMessage**](ClientAPI.md#SendSlackNotificationTestMessage) | **Post** /templates/{template_id}/slack_notifications/{slack_notification_id}/test_message | Send a test Slack message
[**SendSupportFeedback**](ClientAPI.md#SendSupportFeedback) | **Post** /support/feedback | Send feedback
[**SplitPdf**](ClientAPI.md#SplitPdf) | **Post** /jobs/split_pdf | Split a PDF
[**TestAuthentication**](ClientAPI.md#TestAuthentication) | **Get** /authentication | Test authentication
[**UpdateAccountEmailAction**](ClientAPI.md#UpdateAccountEmailAction) | **Put** /email_actions/{email_action_id} | Update an account email action
[**UpdateAccountSlackNotification**](ClientAPI.md#UpdateAccountSlackNotification) | **Put** /slack_notifications/{slack_notification_id} | Update an account Slack notification
[**UpdateEmailAction**](ClientAPI.md#UpdateEmailAction) | **Put** /templates/{template_id}/email_actions/{email_action_id} | Update an email action
[**UpdateEmailActionCustomization**](ClientAPI.md#UpdateEmailActionCustomization) | **Put** /templates/{template_id}/email_actions/{email_action_id}/customization | Customize an account email action for a template
[**UpdateSignatureRequest**](ClientAPI.md#UpdateSignatureRequest) | **Put** /signature_requests/{signature_request_id} | Update a signature request
[**UpdateSlackNotification**](ClientAPI.md#UpdateSlackNotification) | **Put** /templates/{template_id}/slack_notifications/{slack_notification_id} | Update a Slack notification
[**UpdateSlackNotificationCustomization**](ClientAPI.md#UpdateSlackNotificationCustomization) | **Put** /templates/{template_id}/slack_notifications/{slack_notification_id}/customization | Customize an account Slack notification for a template
[**UpdateTemplate**](ClientAPI.md#UpdateTemplate) | **Put** /templates/{template_id} | Update a template
[**UpdateTemplateDocument**](ClientAPI.md#UpdateTemplateDocument) | **Put** /templates/{template_id}/document | Replace a template's document
[**UpdateTemplateFields**](ClientAPI.md#UpdateTemplateFields) | **Put** /templates/{template_id}/fields | Update a template's fields
[**UpdateWebhook**](ClientAPI.md#UpdateWebhook) | **Put** /webhooks/{webhook_id} | Update a webhook
[**UploadTemplate**](ClientAPI.md#UploadTemplate) | **Post** /templates/upload | Create a template from an uploaded PDF or Word document
[**UploadTemplateDocument**](ClientAPI.md#UploadTemplateDocument) | **Put** /templates/{template_id}/document/upload | Replace a template's document with an uploaded file
[**ValidateSubmission**](ClientAPI.md#ValidateSubmission) | **Post** /templates/{template_id}/submissions/validate | Check a submission without creating it
[**VerifyEmailDomain**](ClientAPI.md#VerifyEmailDomain) | **Post** /email_domains/{email_domain_id}/verify | Verify an email domain
[**WatermarkPdf**](ClientAPI.md#WatermarkPdf) | **Post** /jobs/watermark_pdf | Watermark a PDF



## AddPageNumbers

> Job AddPageNumbers(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Add page numbers



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewAddPageNumbersRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // AddPageNumbersRequest | The PDF, and where to put the page numbers.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.AddPageNumbers(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.AddPageNumbers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddPageNumbers`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.AddPageNumbers`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAddPageNumbersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AddPageNumbersRequest**](AddPageNumbersRequest.md) | The PDF, and where to put the page numbers. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## AddTemplateFields

> TemplateFields AddTemplateFields(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Add fields to a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewAddTemplateFieldsRequest([]openapiclient.FieldInput{*openapiclient.NewFieldInput()}) // AddTemplateFieldsRequest | The fields to add to the template's draft.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.AddTemplateFields(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.AddTemplateFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddTemplateFields`: TemplateFields
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.AddTemplateFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddTemplateFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**AddTemplateFieldsRequest**](AddTemplateFieldsRequest.md) | The fields to add to the template's draft. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplateFields**](TemplateFields.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## AskSupportHelp

> SupportHelp AskSupportHelp(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Ask for help



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewAskSupportHelpRequest("Question_example") // AskSupportHelpRequest | A question about DocSpring. Never include secrets, credentials or your users' data.
	wait := true // bool | On a sync.api host, whether to wait for the answer (the default). With `false`, and on other hosts, the response is the pending help request: get it until its `state` isn't `pending`. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.AskSupportHelp(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.AskSupportHelp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AskSupportHelp`: SupportHelp
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.AskSupportHelp`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAskSupportHelpRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AskSupportHelpRequest**](AskSupportHelpRequest.md) | A question about DocSpring. Never include secrets, credentials or your users' data. | 
 **wait** | **bool** | On a sync.api host, whether to wait for the answer (the default). With `false`, and on other hosts, the response is the pending help request: get it until its `state` isn't `pending`. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SupportHelp**](SupportHelp.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CancelSubmission

> Submission CancelSubmission(ctx, submissionId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Cancel a submission's signature requests



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionId := "sub_1234567890abcdef03" // string | The submission's ID.
	body := *openapiclient.NewCancelSubmissionRequest() // CancelSubmissionRequest | Why the signature requests are cancelled. The body can be left out.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CancelSubmission(context.Background(), submissionId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CancelSubmission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelSubmission`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CancelSubmission`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** | The submission's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelSubmissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CancelSubmissionRequest**](CancelSubmissionRequest.md) | Why the signature requests are cancelled. The body can be left out. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CompressPdf

> Job CompressPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Compress a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCompressPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // CompressPdfRequest | The PDF to compress. Compression is lossless: streams are recompressed and objects packed, and images keep their quality. A PDF that can't be made smaller comes back as it was.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CompressPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CompressPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CompressPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CompressPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCompressPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CompressPdfRequest**](CompressPdfRequest.md) | The PDF to compress. Compression is lossless: streams are recompressed and objects packed, and images keep their quality. A PDF that can't be made smaller comes back as it was. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CopyTemplate

> Template CopyTemplate(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Copy a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewCopyTemplateRequest() // CopyTemplateRequest | Settings for the copy. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CopyTemplate(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CopyTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CopyTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CopyTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCopyTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CopyTemplateRequest**](CopyTemplateRequest.md) | Settings for the copy. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateAccountEmailAction

> EmailAction CreateAccountEmailAction(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create an account email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateAccountEmailActionRequest() // CreateAccountEmailActionRequest | The account email action to create. Properties left out get their defaults, and it sends for every template unless it lists `template_ids` or `folder_ids`.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateAccountEmailAction(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateAccountEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAccountEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateAccountEmailAction`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAccountEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateAccountEmailActionRequest**](CreateAccountEmailActionRequest.md) | The account email action to create. Properties left out get their defaults, and it sends for every template unless it lists `template_ids` or `folder_ids`. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateAccountSlackNotification

> SlackNotification CreateAccountSlackNotification(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create an account Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateAccountSlackNotificationRequest("WebhookUrl_example") // CreateAccountSlackNotificationRequest | The account Slack notification to create. Properties left out get their defaults, and it posts for every template unless it lists `template_ids` or `folder_ids`.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateAccountSlackNotification(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateAccountSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAccountSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateAccountSlackNotification`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAccountSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateAccountSlackNotificationRequest**](CreateAccountSlackNotificationRequest.md) | The account Slack notification to create. Properties left out get their defaults, and it posts for every template unless it lists `template_ids` or `folder_ids`. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateCombinedPdf

> CombinedPdf CreateCombinedPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Combine PDFs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateCombinedPdfRequest([]openapiclient.CombinedPdfSourceInput{openapiclient.CombinedPdfSourceInput{CombinedPdfSourcePdf: openapiclient.NewCombinedPdfSourcePdf("Type_example", "Id_example")}}) // CreateCombinedPdfRequest | The PDFs to merge, and the combined PDF's settings.
	wait := true // bool | Wait until the PDF has been generated before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateCombinedPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateCombinedPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCombinedPdf`: CombinedPdf
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateCombinedPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCombinedPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateCombinedPdfRequest**](CreateCombinedPdfRequest.md) | The PDFs to merge, and the combined PDF's settings. | 
 **wait** | **bool** | Wait until the PDF has been generated before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**CombinedPdf**](CombinedPdf.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateCustomFileFromUpload

> CustomFile CreateCustomFileFromUpload(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create a custom file from an upload



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateCustomFileFromUploadRequest("CacheId_example") // CreateCustomFileFromUploadRequest | The uploaded file to create the custom file from.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateCustomFileFromUpload(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateCustomFileFromUpload``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCustomFileFromUpload`: CustomFile
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateCustomFileFromUpload`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateCustomFileFromUploadRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateCustomFileFromUploadRequest**](CreateCustomFileFromUploadRequest.md) | The uploaded file to create the custom file from. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**CustomFile**](CustomFile.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateEmailAction

> EmailAction CreateEmailAction(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create an email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	body := *openapiclient.NewCreateEmailActionRequest() // CreateEmailActionRequest | The email action to create. Properties left out get their defaults.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateEmailAction(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateEmailActionRequest**](CreateEmailActionRequest.md) | The email action to create. Properties left out get their defaults. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateEmailDomain

> EmailDomain CreateEmailDomain(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Add an email domain



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateEmailDomainRequest("Domain_example") // CreateEmailDomainRequest | The domain to add.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateEmailDomain(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateEmailDomain``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateEmailDomain`: EmailDomain
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateEmailDomain`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateEmailDomainRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateEmailDomainRequest**](CreateEmailDomainRequest.md) | The domain to add. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailDomain**](EmailDomain.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateFolder

> Folder CreateFolder(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateFolderRequest("Name_example") // CreateFolderRequest | The folder to create.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateFolder(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateFolder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateFolder`: Folder
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateFolder`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateFolderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateFolderRequest**](CreateFolderRequest.md) | The folder to create. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Folder**](Folder.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateSignatureRequestEvent

> SignatureRequestEvent CreateSignatureRequestEvent(ctx, signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Record a signature request event



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	signatureRequestId := "srq_1234567890abcdef01" // string | The signature request's ID.
	body := *openapiclient.NewCreateSignatureRequestEventRequest(openapiclient.SignatureRequestEventType("send_request")) // CreateSignatureRequestEventRequest | The event to record.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateSignatureRequestEvent(context.Background(), signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateSignatureRequestEvent``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSignatureRequestEvent`: SignatureRequestEvent
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateSignatureRequestEvent`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signatureRequestId** | **string** | The signature request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateSignatureRequestEventRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateSignatureRequestEventRequest**](CreateSignatureRequestEventRequest.md) | The event to record. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SignatureRequestEvent**](SignatureRequestEvent.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateSignatureRequestToken

> SignatureRequestToken CreateSignatureRequestToken(ctx, signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create a signature request token



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	signatureRequestId := "srq_1234567890abcdef01" // string | The signature request's ID.
	body := *openapiclient.NewCreateSignatureRequestTokenRequest() // CreateSignatureRequestTokenRequest | The kind of link to make. Send no body for an `api` token. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateSignatureRequestToken(context.Background(), signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateSignatureRequestToken``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSignatureRequestToken`: SignatureRequestToken
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateSignatureRequestToken`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signatureRequestId** | **string** | The signature request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateSignatureRequestTokenRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateSignatureRequestTokenRequest**](CreateSignatureRequestTokenRequest.md) | The kind of link to make. Send no body for an `api` token. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SignatureRequestToken**](SignatureRequestToken.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateSlackNotification

> SlackNotification CreateSlackNotification(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create a Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	body := *openapiclient.NewCreateSlackNotificationRequest("WebhookUrl_example") // CreateSlackNotificationRequest | The Slack notification to create. Properties left out get their defaults.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateSlackNotification(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateSlackNotificationRequest**](CreateSlackNotificationRequest.md) | The Slack notification to create. Properties left out get their defaults. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateSubmission

> Submission CreateSubmission(ctx, templateId).Body(body).Version(version).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Create a submission



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewCreateSubmissionRequest() // CreateSubmissionRequest | The submission's data and settings.
	version := "version_example" // string | The template version to use: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`. (optional)
	wait := true // bool | Wait until the files have been generated before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateSubmission(context.Background(), templateId).Body(body).Version(version).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateSubmission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSubmission`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateSubmission`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateSubmissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateSubmissionRequest**](CreateSubmissionRequest.md) | The submission's data and settings. | 
 **version** | **string** | The template version to use: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`. | 
 **wait** | **bool** | Wait until the files have been generated before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateSubmissionBatch

> SubmissionBatch CreateSubmissionBatch(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Create a submission batch



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateSubmissionBatchRequest([]openapiclient.SubmissionInput{*openapiclient.NewSubmissionInput()}) // CreateSubmissionBatchRequest | The submissions to create, and the settings they share.
	wait := true // bool | Wait until every file in the batch has been generated before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateSubmissionBatch(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateSubmissionBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateSubmissionBatch`: SubmissionBatch
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateSubmissionBatch`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateSubmissionBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateSubmissionBatchRequest**](CreateSubmissionBatchRequest.md) | The submissions to create, and the settings they share. | 
 **wait** | **bool** | Wait until every file in the batch has been generated before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SubmissionBatch**](SubmissionBatch.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateTemplate

> Template CreateTemplate(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Create a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateTemplateRequest(openapiclient.TemplateType("pdf")) // CreateTemplateRequest | The template to create.
	wait := true // bool | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateTemplate(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateTemplateRequest**](CreateTemplateRequest.md) | The template to create. | 
 **wait** | **bool** | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateTemplatePreview

> TemplatePreview CreateTemplatePreview(ctx, templateId).Body(body).Version(version).IdempotencyKey(idempotencyKey).Execute()

Preview a template with data



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef02" // string | The template's ID.
	body := *openapiclient.NewCreateTemplatePreviewRequest(map[string]interface{}{"key": interface{}(123)}) // CreateTemplatePreviewRequest | The data to render the template with.
	version := "version_example" // string | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateTemplatePreview(context.Background(), templateId).Body(body).Version(version).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateTemplatePreview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateTemplatePreview`: TemplatePreview
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateTemplatePreview`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateTemplatePreviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**CreateTemplatePreviewRequest**](CreateTemplatePreviewRequest.md) | The data to render the template with. | 
 **version** | **string** | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplatePreview**](TemplatePreview.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## CreateWebhook

> Webhook CreateWebhook(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Create a webhook



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewCreateWebhookRequest("Url_example", []openapiclient.WebhookEventType{openapiclient.WebhookEventType("submission.processed")}) // CreateWebhookRequest | The webhook to create.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.CreateWebhook(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.CreateWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateWebhook`: Webhook
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.CreateWebhook`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateWebhookRequest**](CreateWebhookRequest.md) | The webhook to create. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Webhook**](Webhook.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DecryptPdf

> Job DecryptPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Decrypt a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewDecryptPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // DecryptPdfRequest | The encrypted PDF and its password. A PDF that only limits printing or copying opens without one, and decrypting it removes the limits.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DecryptPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DecryptPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DecryptPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DecryptPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDecryptPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**DecryptPdfRequest**](DecryptPdfRequest.md) | The encrypted PDF and its password. A PDF that only limits printing or copying opens without one, and decrypting it removes the limits. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteAccountEmailAction

> EmailAction DeleteAccountEmailAction(ctx, emailActionId).IdempotencyKey(idempotencyKey).Execute()

Delete an account email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailActionId := "emailActionId_example" // string | The account email action's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteAccountEmailAction(context.Background(), emailActionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteAccountEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAccountEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteAccountEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailActionId** | **string** | The account email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAccountEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteAccountSlackNotification

> SlackNotification DeleteAccountSlackNotification(ctx, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()

Delete an account Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	slackNotificationId := "slackNotificationId_example" // string | The account Slack notification's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteAccountSlackNotification(context.Background(), slackNotificationId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteAccountSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAccountSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteAccountSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**slackNotificationId** | **string** | The account Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAccountSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteCustomFile

> CustomFile DeleteCustomFile(ctx, customFileId).IdempotencyKey(idempotencyKey).Execute()

Delete a custom file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	customFileId := "customFileId_example" // string | The custom file's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteCustomFile(context.Background(), customFileId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteCustomFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCustomFile`: CustomFile
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteCustomFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customFileId** | **string** | The custom file's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCustomFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**CustomFile**](CustomFile.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteEmailAction

> EmailAction DeleteEmailAction(ctx, templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()

Delete an email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The email action's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteEmailAction(context.Background(), templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteEmailActionCustomization

> EmailAction DeleteEmailActionCustomization(ctx, templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()

Reset an account email action's customization



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The ID of one of your account's email actions that sends for the template.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteEmailActionCustomization(context.Background(), templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteEmailActionCustomization``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEmailActionCustomization`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteEmailActionCustomization`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The ID of one of your account's email actions that sends for the template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEmailActionCustomizationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteEmailDomain

> EmailDomain DeleteEmailDomain(ctx, emailDomainId).IdempotencyKey(idempotencyKey).Execute()

Remove an email domain



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailDomainId := "emailDomainId_example" // string | The email domain's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteEmailDomain(context.Background(), emailDomainId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteEmailDomain``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteEmailDomain`: EmailDomain
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteEmailDomain`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailDomainId** | **string** | The email domain's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteEmailDomainRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailDomain**](EmailDomain.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteFolder

> Folder DeleteFolder(ctx, folderId).IdempotencyKey(idempotencyKey).Execute()

Delete a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	folderId := "folderId_example" // string | The folder's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteFolder(context.Background(), folderId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteFolder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteFolder`: Folder
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteFolder`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**folderId** | **string** | The folder's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteFolderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Folder**](Folder.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteJob

> Job DeleteJob(ctx, jobId).IdempotencyKey(idempotencyKey).Execute()

Delete a job



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	jobId := "job_1234567890abcdef05" // string | The job's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteJob(context.Background(), jobId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteJob`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteJob`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The job's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteSlackNotification

> SlackNotification DeleteSlackNotification(ctx, templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()

Delete a Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The Slack notification's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteSlackNotification(context.Background(), templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteSlackNotificationCustomization

> SlackNotification DeleteSlackNotificationCustomization(ctx, templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()

Reset an account Slack notification's customization



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The ID of one of your account's Slack notifications that posts for the template.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteSlackNotificationCustomization(context.Background(), templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteSlackNotificationCustomization``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteSlackNotificationCustomization`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteSlackNotificationCustomization`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The ID of one of your account's Slack notifications that posts for the template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteSlackNotificationCustomizationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteTemplate

> Template DeleteTemplate(ctx, templateId).Version(version).IdempotencyKey(idempotencyKey).Execute()

Delete a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef02" // string | The template's ID.
	version := "version_example" // string | Delete only this published version (`1.2.0`) or the draft (`draft`, when no version has been published). Without it, the draft and every published version are deleted. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteTemplate(context.Background(), templateId).Version(version).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | Delete only this published version (`1.2.0`) or the draft (`draft`, when no version has been published). Without it, the draft and every published version are deleted. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## DeleteWebhook

> Webhook DeleteWebhook(ctx, webhookId).IdempotencyKey(idempotencyKey).Execute()

Delete a webhook



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	webhookId := "webhookId_example" // string | The webhook's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.DeleteWebhook(context.Background(), webhookId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.DeleteWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteWebhook`: Webhook
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.DeleteWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**webhookId** | **string** | The webhook's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Webhook**](Webhook.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## EncryptPdf

> Job EncryptPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Encrypt a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewEncryptPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // EncryptPdfRequest | The PDF, and the passwords and permissions to encrypt it with (AES-256).
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.EncryptPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.EncryptPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `EncryptPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.EncryptPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiEncryptPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**EncryptPdfRequest**](EncryptPdfRequest.md) | The PDF, and the passwords and permissions to encrypt it with (AES-256). | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ExpireCombinedPdf

> CombinedPdf ExpireCombinedPdf(ctx, combinedPdfId).IdempotencyKey(idempotencyKey).Execute()

Expire a combined PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	combinedPdfId := "com_1234567890abcdef05" // string | The combined PDF's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ExpireCombinedPdf(context.Background(), combinedPdfId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ExpireCombinedPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExpireCombinedPdf`: CombinedPdf
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ExpireCombinedPdf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**combinedPdfId** | **string** | The combined PDF's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiExpireCombinedPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**CombinedPdf**](CombinedPdf.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ExpireSubmission

> Submission ExpireSubmission(ctx, submissionId).IdempotencyKey(idempotencyKey).Execute()

Expire a submission



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionId := "sub_1234567890abcdef01" // string | The submission's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ExpireSubmission(context.Background(), submissionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ExpireSubmission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExpireSubmission`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ExpireSubmission`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** | The submission's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiExpireSubmissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ExtractPages

> Job ExtractPages(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Extract pages from a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewExtractPagesRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}, "Pages_example") // ExtractPagesRequest | The PDF, and the pages to put in the new one.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ExtractPages(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ExtractPages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExtractPages`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ExtractPages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiExtractPagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ExtractPagesRequest**](ExtractPagesRequest.md) | The PDF, and the pages to put in the new one. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## FlattenPdf

> Job FlattenPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Flatten a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewFlattenPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // FlattenPdfRequest | The PDF whose form fields and annotations become part of its pages, so they can't be changed.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.FlattenPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.FlattenPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `FlattenPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.FlattenPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiFlattenPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**FlattenPdfRequest**](FlattenPdfRequest.md) | The PDF whose form fields and annotations become part of its pages, so they can't be changed. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GenerateSubmissionFiles

> Submission GenerateSubmissionFiles(ctx, submissionId).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Generate more files



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionId := "sub_1234567890abcdef01" // string | The submission's ID.
	body := *openapiclient.NewGenerateSubmissionFilesRequest([]openapiclient.GenerateFilesFormat{openapiclient.GenerateFilesFormat("pdf")}) // GenerateSubmissionFilesRequest | The formats to make.
	wait := true // bool | Wait until the files have been generated before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GenerateSubmissionFiles(context.Background(), submissionId).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GenerateSubmissionFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GenerateSubmissionFiles`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GenerateSubmissionFiles`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** | The submission's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGenerateSubmissionFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**GenerateSubmissionFilesRequest**](GenerateSubmissionFilesRequest.md) | The formats to make. | 
 **wait** | **bool** | Wait until the files have been generated before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GenerateSubmissionPreview

> Submission GenerateSubmissionPreview(ctx, submissionId).IdempotencyKey(idempotencyKey).Execute()

Generate a preview PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionId := "sub_1234567890abcdef03" // string | The submission's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GenerateSubmissionPreview(context.Background(), submissionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GenerateSubmissionPreview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GenerateSubmissionPreview`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GenerateSubmissionPreview`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** | The submission's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGenerateSubmissionPreviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetAccountEmailAction

> EmailAction GetAccountEmailAction(ctx, emailActionId).Execute()

Get an account email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailActionId := "emailActionId_example" // string | The account email action's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetAccountEmailAction(context.Background(), emailActionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetAccountEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAccountEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetAccountEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailActionId** | **string** | The account email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAccountEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetAccountSlackNotification

> SlackNotification GetAccountSlackNotification(ctx, slackNotificationId).Execute()

Get an account Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	slackNotificationId := "slackNotificationId_example" // string | The account Slack notification's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetAccountSlackNotification(context.Background(), slackNotificationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetAccountSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAccountSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetAccountSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**slackNotificationId** | **string** | The account Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAccountSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetCombinedPdf

> CombinedPdf GetCombinedPdf(ctx, combinedPdfId).Execute()

Get a combined PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	combinedPdfId := "com_1234567890abcdef05" // string | The combined PDF's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetCombinedPdf(context.Background(), combinedPdfId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetCombinedPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCombinedPdf`: CombinedPdf
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetCombinedPdf`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**combinedPdfId** | **string** | The combined PDF's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCombinedPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CombinedPdf**](CombinedPdf.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetCustomFile

> CustomFile GetCustomFile(ctx, customFileId).Execute()

Get a custom file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	customFileId := "customFileId_example" // string | The custom file's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetCustomFile(context.Background(), customFileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetCustomFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCustomFile`: CustomFile
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetCustomFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**customFileId** | **string** | The custom file's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCustomFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CustomFile**](CustomFile.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetEmailAction

> EmailAction GetEmailAction(ctx, templateId, emailActionId).Execute()

Get an email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The email action's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetEmailAction(context.Background(), templateId, emailActionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetEmailDomain

> EmailDomain GetEmailDomain(ctx, emailDomainId).Execute()

Get an email domain



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailDomainId := "emailDomainId_example" // string | The email domain's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetEmailDomain(context.Background(), emailDomainId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetEmailDomain``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetEmailDomain`: EmailDomain
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetEmailDomain`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailDomainId** | **string** | The email domain's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetEmailDomainRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**EmailDomain**](EmailDomain.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetFolder

> Folder GetFolder(ctx, folderId).Execute()

Get a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	folderId := "folderId_example" // string | The folder's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetFolder(context.Background(), folderId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetFolder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetFolder`: Folder
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetFolder`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**folderId** | **string** | The folder's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetFolderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Folder**](Folder.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetJob

> Job GetJob(ctx, jobId).Execute()

Get a job



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	jobId := "job_1234567890abcdef05" // string | The job's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetJob(context.Background(), jobId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetJob`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetJob`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**jobId** | **string** | The job's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetPresignUrl

> UploadPresign GetPresignUrl(ctx).Execute()

Get a presigned URL to upload a file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetPresignUrl(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetPresignUrl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPresignUrl`: UploadPresign
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetPresignUrl`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetPresignUrlRequest struct via the builder pattern


### Return type

[**UploadPresign**](UploadPresign.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSignatureRequest

> SignatureRequest GetSignatureRequest(ctx, signatureRequestId).Execute()

Get a signature request



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	signatureRequestId := "srq_1234567890abcdef01" // string | The signature request's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSignatureRequest(context.Background(), signatureRequestId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSignatureRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSignatureRequest`: SignatureRequest
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSignatureRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signatureRequestId** | **string** | The signature request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSignatureRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SignatureRequest**](SignatureRequest.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSlackNotification

> SlackNotification GetSlackNotification(ctx, templateId, slackNotificationId).Execute()

Get a Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The Slack notification's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSlackNotification(context.Background(), templateId, slackNotificationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSubmission

> Submission GetSubmission(ctx, submissionId).Execute()

Get a submission



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionId := "sub_1234567890abcdef01" // string | The submission's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSubmission(context.Background(), submissionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSubmission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSubmission`: Submission
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSubmission`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionId** | **string** | The submission's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSubmissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Submission**](Submission.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSubmissionBatch

> SubmissionBatch GetSubmissionBatch(ctx, submissionBatchId).IncludeData(includeData).Execute()

Get a batch



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	submissionBatchId := "sbb_1234567890abcdef05" // string | The batch's ID.
	includeData := true // bool | Include each submission's `data` (null without it). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSubmissionBatch(context.Background(), submissionBatchId).IncludeData(includeData).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSubmissionBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSubmissionBatch`: SubmissionBatch
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSubmissionBatch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**submissionBatchId** | **string** | The batch's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSubmissionBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **includeData** | **bool** | Include each submission's `data` (null without it). | 

### Return type

[**SubmissionBatch**](SubmissionBatch.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSupportHelp

> SupportHelp GetSupportHelp(ctx, supportHelpId).Execute()

Get a help request



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	supportHelpId := "supportHelpId_example" // string | The help request's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSupportHelp(context.Background(), supportHelpId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSupportHelp``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSupportHelp`: SupportHelp
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSupportHelp`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**supportHelpId** | **string** | The help request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSupportHelpRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SupportHelp**](SupportHelp.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetSupportTicket

> SupportTicket GetSupportTicket(ctx, ticketId).AfterMessageId(afterMessageId).Execute()

Get a support ticket



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	ticketId := "ticketId_example" // string | The support ticket's ID.
	afterMessageId := "smg_1234567890abcdef01" // string | Only return the messages after this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetSupportTicket(context.Background(), ticketId).AfterMessageId(afterMessageId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetSupportTicket``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSupportTicket`: SupportTicket
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetSupportTicket`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ticketId** | **string** | The support ticket's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSupportTicketRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **afterMessageId** | **string** | Only return the messages after this one. | 

### Return type

[**SupportTicket**](SupportTicket.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplate

> Template GetTemplate(ctx, templateId).Version(version).Execute()

Get a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	version := "latest" // string | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplate(context.Background(), templateId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplateDiff

> TemplateDiff GetTemplateDiff(ctx, templateId).Version(version).Execute()

Compare a version of a template with the one before it



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	version := "0.1.0" // string | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplateDiff(context.Background(), templateId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplateDiff``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateDiff`: TemplateDiff
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplateDiff`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateDiffRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. | 

### Return type

[**TemplateDiff**](TemplateDiff.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplateModelCode

> TemplateModelCode GetTemplateModelCode(ctx, templateId).Lang(lang).Version(version).JustTypes(justTypes).Execute()

Generate typed code for a template's submission data



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	lang := openapiclient.ModelCodeLanguage("typescript") // ModelCodeLanguage | The language to generate the code in.
	version := "draft" // string | The template version: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`, the version a submission uses by default. (optional)
	justTypes := true // bool | Return only the types (interfaces, classes or structs), without the code that converts JSON to and from them. Default false. JavaScript has no types, PHP has no types-only code, and Rust's code is only types (serde converts the JSON), so theirs is the same either way. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplateModelCode(context.Background(), templateId).Lang(lang).Version(version).JustTypes(justTypes).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplateModelCode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateModelCode`: TemplateModelCode
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplateModelCode`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateModelCodeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **lang** | [**ModelCodeLanguage**](ModelCodeLanguage.md) | The language to generate the code in. | 
 **version** | **string** | The template version: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`, the version a submission uses by default. | 
 **justTypes** | **bool** | Return only the types (interfaces, classes or structs), without the code that converts JSON to and from them. Default false. JavaScript has no types, PHP has no types-only code, and Rust's code is only types (serde converts the JSON), so theirs is the same either way. | 

### Return type

[**TemplateModelCode**](TemplateModelCode.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplatePageImages

> TemplatePageImages GetTemplatePageImages(ctx, templateId).Version(version).Execute()

Get images of a template's pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	version := "latest" // string | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplatePageImages(context.Background(), templateId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplatePageImages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplatePageImages`: TemplatePageImages
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplatePageImages`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplatePageImagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. | 

### Return type

[**TemplatePageImages**](TemplatePageImages.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplatePreview

> TemplatePreview GetTemplatePreview(ctx, templateId, previewId).Execute()

Get a template preview



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef02" // string | The template's ID.
	previewId := "tpv_1234567890abcdef0123" // string | The preview's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplatePreview(context.Background(), templateId, previewId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplatePreview``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplatePreview`: TemplatePreview
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplatePreview`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**previewId** | **string** | The preview's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplatePreviewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**TemplatePreview**](TemplatePreview.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetTemplateSchema

> map[string]interface{} GetTemplateSchema(ctx, templateId).Version(version).Execute()

Get the JSON Schema of a template's submission data



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	version := "draft" // string | The template version: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`, the version a submission uses by default. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetTemplateSchema(context.Background(), templateId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetTemplateSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetTemplateSchema`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetTemplateSchema`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetTemplateSchemaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | The template version: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`, the version a submission uses by default. | 

### Return type

**map[string]interface{}**

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## GetWebhook

> Webhook GetWebhook(ctx, webhookId).Execute()

Get a webhook



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	webhookId := "webhookId_example" // string | The webhook's ID.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.GetWebhook(context.Background(), webhookId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.GetWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetWebhook`: Webhook
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.GetWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**webhookId** | **string** | The webhook's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Webhook**](Webhook.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## HtmlToPdf

> Job HtmlToPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Convert HTML to a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewHTMLToPdfRequest() // HTMLToPdfRequest | A page of HTML to convert to PDF, as `html` or as a file in `input` (one of them), with the page's settings. The Standard engine converts it unless you ask for Chromium: it doesn't run JavaScript, so a page with a script element fails with a message that says to send `engine` `chromium`. Images, stylesheets and fonts the page links to are downloaded, and on the Standard engine a link that can't be downloaded fails the job with a message naming it.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.HtmlToPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.HtmlToPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HtmlToPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.HtmlToPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHtmlToPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**HTMLToPdfRequest**](HTMLToPdfRequest.md) | A page of HTML to convert to PDF, as `html` or as a file in `input` (one of them), with the page's settings. The Standard engine converts it unless you ask for Chromium: it doesn't run JavaScript, so a page with a script element fails with a message that says to send `engine` `chromium`. Images, stylesheets and fonts the page links to are downloaded, and on the Standard engine a link that can't be downloaded fails the job with a message naming it. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ImagesToPdf

> Job ImagesToPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Convert images to a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewImagesToPdfRequest([]openapiclient.JobSourceInput{openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}}) // ImagesToPdfRequest | The PNG and JPEG images, one per page, in order.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ImagesToPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ImagesToPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ImagesToPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ImagesToPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiImagesToPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ImagesToPdfRequest**](ImagesToPdfRequest.md) | The PNG and JPEG images, one per page, in order. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListAccountEmailActions

> EmailActionList ListAccountEmailActions(ctx).Limit(limit).Cursor(cursor).Execute()

List account email actions



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListAccountEmailActions(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListAccountEmailActions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAccountEmailActions`: EmailActionList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListAccountEmailActions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAccountEmailActionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**EmailActionList**](EmailActionList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListAccountSlackNotifications

> SlackNotificationList ListAccountSlackNotifications(ctx).Limit(limit).Cursor(cursor).Execute()

List account Slack notifications



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListAccountSlackNotifications(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListAccountSlackNotifications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAccountSlackNotifications`: SlackNotificationList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListAccountSlackNotifications`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAccountSlackNotificationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**SlackNotificationList**](SlackNotificationList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListCombinedPdfs

> CombinedPdfList ListCombinedPdfs(ctx).Limit(limit).Cursor(cursor).Execute()

List combined PDFs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListCombinedPdfs(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListCombinedPdfs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCombinedPdfs`: CombinedPdfList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListCombinedPdfs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCombinedPdfsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**CombinedPdfList**](CombinedPdfList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListCustomFiles

> CustomFileList ListCustomFiles(ctx).Limit(limit).Cursor(cursor).Execute()

List custom files



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListCustomFiles(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListCustomFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCustomFiles`: CustomFileList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListCustomFiles`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCustomFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**CustomFileList**](CustomFileList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListEmailActions

> EmailActionList ListEmailActions(ctx, templateId).Limit(limit).Cursor(cursor).Execute()

List email actions



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListEmailActions(context.Background(), templateId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListEmailActions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEmailActions`: EmailActionList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListEmailActions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListEmailActionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**EmailActionList**](EmailActionList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListEmailDomains

> EmailDomainList ListEmailDomains(ctx).Limit(limit).Cursor(cursor).Execute()

List email domains



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListEmailDomains(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListEmailDomains``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListEmailDomains`: EmailDomainList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListEmailDomains`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListEmailDomainsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**EmailDomainList**](EmailDomainList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListFolders

> FolderList ListFolders(ctx).ParentFolderId(parentFolderId).Limit(limit).Cursor(cursor).Execute()

List folders



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	parentFolderId := "fld_1234567890abcdef02" // string | Only list the folders in this folder. Without it, the list has every folder, at any depth. (optional)
	limit := int32(2) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "fld_1234567890abcdef02" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListFolders(context.Background()).ParentFolderId(parentFolderId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListFolders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListFolders`: FolderList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListFolders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListFoldersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **parentFolderId** | **string** | Only list the folders in this folder. Without it, the list has every folder, at any depth. | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**FolderList**](FolderList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListJobs

> JobList ListJobs(ctx).Operation(operation).Limit(limit).Cursor(cursor).Execute()

List jobs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	operation := openapiclient.JobOperationFilter("split_pdf") // JobOperationFilter | Only list jobs that ran this tool. (optional)
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListJobs(context.Background()).Operation(operation).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListJobs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListJobs`: JobList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListJobs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListJobsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **operation** | [**JobOperationFilter**](JobOperationFilter.md) | Only list jobs that ran this tool. | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**JobList**](JobList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListSlackNotifications

> SlackNotificationList ListSlackNotifications(ctx, templateId).Limit(limit).Cursor(cursor).Execute()

List Slack notifications



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListSlackNotifications(context.Background(), templateId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListSlackNotifications``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSlackNotifications`: SlackNotificationList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListSlackNotifications`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListSlackNotificationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**SlackNotificationList**](SlackNotificationList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListSubmissions

> SubmissionList ListSubmissions(ctx).TemplateId(templateId).Test(test).CreatedAfter(createdAfter).CreatedBefore(createdBefore).IncludeData(includeData).Limit(limit).Cursor(cursor).State(state).IncludeFiles(includeFiles).Execute()

List submissions



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | Only list this template's submissions. (optional)
	test := false // bool | Only list test submissions (true) or live submissions (false). (optional)
	createdAfter := time.Now() // time.Time | Only list submissions created after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). (optional)
	createdBefore := time.Now() // time.Time | Only list submissions created before this time. (optional)
	includeData := true // bool | Include each submission's `data` (null without it). (optional)
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)
	state := openapiclient.SubmissionState("pending") // SubmissionState | Only list submissions in this state (one state per request). The ones that failed are `invalid_data`, `error`, `syntax_error`, `image_download_failed` and `image_processing_failed`, and one still `pending` an hour after it was created is stuck. (optional)
	includeFiles := true // bool | Include each submission's generated files and their download links (`files`, empty without it), without the page images' links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListSubmissions(context.Background()).TemplateId(templateId).Test(test).CreatedAfter(createdAfter).CreatedBefore(createdBefore).IncludeData(includeData).Limit(limit).Cursor(cursor).State(state).IncludeFiles(includeFiles).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListSubmissions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSubmissions`: SubmissionList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListSubmissions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSubmissionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **templateId** | **string** | Only list this template's submissions. | 
 **test** | **bool** | Only list test submissions (true) or live submissions (false). | 
 **createdAfter** | **time.Time** | Only list submissions created after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). | 
 **createdBefore** | **time.Time** | Only list submissions created before this time. | 
 **includeData** | **bool** | Include each submission's `data` (null without it). | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 
 **state** | [**SubmissionState**](SubmissionState.md) | Only list submissions in this state (one state per request). The ones that failed are `invalid_data`, `error`, `syntax_error`, `image_download_failed` and `image_processing_failed`, and one still `pending` an hour after it was created is stuck. | 
 **includeFiles** | **bool** | Include each submission's generated files and their download links (`files`, empty without it), without the page images' links. | 

### Return type

[**SubmissionList**](SubmissionList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListSupportTickets

> SupportTicketList ListSupportTickets(ctx).Status(status).Session(session).UpdatedSince(updatedSince).Limit(limit).Cursor(cursor).Execute()

List support tickets



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	status := openapiclient.SupportTicketListStatus("open") // SupportTicketListStatus | `open` (the default): every ticket that isn't resolved or closed, plus any ticket with a reply from the DocSpring team that hasn't been read. `closed`: the rest. `all`: every ticket. (optional)
	session := "rental-application" // string | Only list the tickets opened with this session label. (optional)
	updatedSince := time.Now() // time.Time | Only list tickets updated after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). (optional)
	limit := int32(2) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "tkt_1234567890abcdef03" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListSupportTickets(context.Background()).Status(status).Session(session).UpdatedSince(updatedSince).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListSupportTickets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListSupportTickets`: SupportTicketList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListSupportTickets`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListSupportTicketsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **status** | [**SupportTicketListStatus**](SupportTicketListStatus.md) | `open` (the default): every ticket that isn't resolved or closed, plus any ticket with a reply from the DocSpring team that hasn't been read. `closed`: the rest. `all`: every ticket. | 
 **session** | **string** | Only list the tickets opened with this session label. | 
 **updatedSince** | **time.Time** | Only list tickets updated after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**SupportTicketList**](SupportTicketList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListTemplateFields

> TemplateFields ListTemplateFields(ctx, templateId).Version(version).Execute()

List a template's fields



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	version := "latest" // string | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListTemplateFields(context.Background(), templateId).Version(version).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListTemplateFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTemplateFields`: TemplateFields
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListTemplateFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListTemplateFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **version** | **string** | A published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `draft`. | 

### Return type

[**TemplateFields**](TemplateFields.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListTemplateSubmissions

> SubmissionList ListTemplateSubmissions(ctx, templateId).Test(test).CreatedAfter(createdAfter).CreatedBefore(createdBefore).IncludeData(includeData).Limit(limit).Cursor(cursor).State(state).IncludeFiles(includeFiles).Execute()

List a template's submissions



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	test := true // bool | Only list test submissions (true) or live submissions (false). (optional)
	createdAfter := time.Now() // time.Time | Only list submissions created after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). (optional)
	createdBefore := time.Now() // time.Time | Only list submissions created before this time. (optional)
	includeData := true // bool | Include each submission's `data` (null without it). (optional)
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)
	state := openapiclient.SubmissionState("pending") // SubmissionState | Only list submissions in this state (one state per request). The ones that failed are `invalid_data`, `error`, `syntax_error`, `image_download_failed` and `image_processing_failed`, and one still `pending` an hour after it was created is stuck. (optional)
	includeFiles := true // bool | Include each submission's generated files and their download links (`files`, empty without it), without the page images' links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListTemplateSubmissions(context.Background(), templateId).Test(test).CreatedAfter(createdAfter).CreatedBefore(createdBefore).IncludeData(includeData).Limit(limit).Cursor(cursor).State(state).IncludeFiles(includeFiles).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListTemplateSubmissions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTemplateSubmissions`: SubmissionList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListTemplateSubmissions`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListTemplateSubmissionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **test** | **bool** | Only list test submissions (true) or live submissions (false). | 
 **createdAfter** | **time.Time** | Only list submissions created after this time (RFC 3339, such as `2025-01-31T09:00:00Z`). | 
 **createdBefore** | **time.Time** | Only list submissions created before this time. | 
 **includeData** | **bool** | Include each submission's `data` (null without it). | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 
 **state** | [**SubmissionState**](SubmissionState.md) | Only list submissions in this state (one state per request). The ones that failed are `invalid_data`, `error`, `syntax_error`, `image_download_failed` and `image_processing_failed`, and one still `pending` an hour after it was created is stuck. | 
 **includeFiles** | **bool** | Include each submission's generated files and their download links (`files`, empty without it), without the page images' links. | 

### Return type

[**SubmissionList**](SubmissionList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListTemplates

> TemplateSummaryList ListTemplates(ctx).Query(query).ParentFolderId(parentFolderId).Limit(limit).Cursor(cursor).Execute()

List templates



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	query := "rental" // string | Only list templates whose name contains this text (ignoring case). `%` and `_` match themselves. (optional)
	parentFolderId := "fld_1234567890abcdef01" // string | Only list the templates in this folder (not in its subfolders). (optional)
	limit := int32(1) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListTemplates(context.Background()).Query(query).ParentFolderId(parentFolderId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListTemplates`: TemplateSummaryList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **query** | **string** | Only list templates whose name contains this text (ignoring case). `%` and `_` match themselves. | 
 **parentFolderId** | **string** | Only list the templates in this folder (not in its subfolders). | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**TemplateSummaryList**](TemplateSummaryList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ListWebhooks

> WebhookList ListWebhooks(ctx).EventType(eventType).Mode(mode).TemplateId(templateId).FolderId(folderId).ApiTokenId(apiTokenId).Limit(limit).Cursor(cursor).Execute()

List webhooks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	eventType := openapiclient.WebhookEventType("submission.processed") // WebhookEventType | Only list webhooks that subscribe to this event. (optional)
	mode := openapiclient.WebhookMode("test") // WebhookMode | Only list webhooks set to this mode. (optional)
	templateId := "tpl_1234567890abcdef01" // string | Only list webhooks scoped to this template. (optional)
	folderId := "folderId_example" // string | Only list webhooks scoped to this folder. (optional)
	apiTokenId := "apiTokenId_example" // string | Only list webhooks scoped to this API token. (optional)
	limit := int32(56) // int32 | How many items to return (1-100, default 50). (optional) (default to 50)
	cursor := "cursor_example" // string | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ListWebhooks(context.Background()).EventType(eventType).Mode(mode).TemplateId(templateId).FolderId(folderId).ApiTokenId(apiTokenId).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ListWebhooks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListWebhooks`: WebhookList
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ListWebhooks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListWebhooksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **eventType** | [**WebhookEventType**](WebhookEventType.md) | Only list webhooks that subscribe to this event. | 
 **mode** | [**WebhookMode**](WebhookMode.md) | Only list webhooks set to this mode. | 
 **templateId** | **string** | Only list webhooks scoped to this template. | 
 **folderId** | **string** | Only list webhooks scoped to this folder. | 
 **apiTokenId** | **string** | Only list webhooks scoped to this API token. | 
 **limit** | **int32** | How many items to return (1-100, default 50). | [default to 50]
 **cursor** | **string** | The previous page's `next_cursor`, to get the next page. It's the ID of that page's last item, so get the next page before you delete or change the items on this one. | 

### Return type

[**WebhookList**](WebhookList.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## MarkdownToPdf

> Job MarkdownToPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Convert Markdown to a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewMarkdownToPdfRequest() // MarkdownToPdfRequest | Markdown to convert to PDF, as `markdown` or as a file in `input` (one of them), with the page's settings. GitHub Flavored Markdown: tables, task lists, strikethrough and raw HTML. DocSpring's stylesheet for Markdown styles it, and your `css` is added after it.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.MarkdownToPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.MarkdownToPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MarkdownToPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.MarkdownToPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMarkdownToPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**MarkdownToPdfRequest**](MarkdownToPdfRequest.md) | Markdown to convert to PDF, as `markdown` or as a file in `input` (one of them), with the page's settings. GitHub Flavored Markdown: tables, task lists, strikethrough and raw HTML. DocSpring's stylesheet for Markdown styles it, and your `css` is added after it. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## MoveFolder

> Folder MoveFolder(ctx, folderId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Move a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	folderId := "folderId_example" // string | The folder's ID.
	body := *openapiclient.NewMoveFolderRequest("ParentFolderId_example") // MoveFolderRequest | Where to move the folder.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.MoveFolder(context.Background(), folderId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.MoveFolder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MoveFolder`: Folder
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.MoveFolder`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**folderId** | **string** | The folder's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMoveFolderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MoveFolderRequest**](MoveFolderRequest.md) | Where to move the folder. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Folder**](Folder.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## MoveTemplate

> Template MoveTemplate(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Move a template to a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewMoveTemplateRequest("ParentFolderId_example") // MoveTemplateRequest | Where to move the template.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.MoveTemplate(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.MoveTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MoveTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.MoveTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMoveTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**MoveTemplateRequest**](MoveTemplateRequest.md) | Where to move the template. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## OpenSupportTicket

> SupportTicket OpenSupportTicket(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Open a support ticket



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewOpenSupportTicketRequest("Title_example", openapiclient.SupportReportKind("bug"), "Description_example") // OpenSupportTicketRequest | A problem that blocks the user, a wrong result or a question for the DocSpring team. Never include secrets, credentials or your users' data.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.OpenSupportTicket(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.OpenSupportTicket``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OpenSupportTicket`: SupportTicket
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.OpenSupportTicket`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiOpenSupportTicketRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**OpenSupportTicketRequest**](OpenSupportTicketRequest.md) | A problem that blocks the user, a wrong result or a question for the DocSpring team. Never include secrets, credentials or your users' data. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SupportTicket**](SupportTicket.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## PdfToImages

> Job PdfToImages(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Render PDF pages as images



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewPDFToImagesRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // PDFToImagesRequest | The PDF, and how to render its pages. Each page becomes one image file, up to 100 pages a job. A submission's page images are free with POST /submissions/{submission_id}/generate_files.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.PdfToImages(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.PdfToImages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PdfToImages`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.PdfToImages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPdfToImagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**PDFToImagesRequest**](PDFToImagesRequest.md) | The PDF, and how to render its pages. Each page becomes one image file, up to 100 pages a job. A submission's page images are free with POST /submissions/{submission_id}/generate_files. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## PdfToText

> Job PdfToText(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Extract text from a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewPDFToTextRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // PDFToTextRequest | The PDF whose text to extract into a .txt file. Scanned pages have no text (there's no OCR yet).
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.PdfToText(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.PdfToText``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PdfToText`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.PdfToText`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPdfToTextRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**PDFToTextRequest**](PDFToTextRequest.md) | The PDF whose text to extract into a .txt file. Scanned pages have no text (there's no OCR yet). | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## PublishTemplateVersion

> TemplateVersion PublishTemplateVersion(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Publish a template version



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewPublishTemplateVersionRequest(openapiclient.TemplateVersionType("major")) // PublishTemplateVersionRequest | The version to publish.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.PublishTemplateVersion(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.PublishTemplateVersion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PublishTemplateVersion`: TemplateVersion
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.PublishTemplateVersion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPublishTemplateVersionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PublishTemplateVersionRequest**](PublishTemplateVersionRequest.md) | The version to publish. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplateVersion**](TemplateVersion.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## RemoveTemplateFields

> TemplateFields RemoveTemplateFields(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Remove fields from a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewRemoveTemplateFieldsRequest([]int32{int32(123)}) // RemoveTemplateFieldsRequest | The fields to remove from the template's draft.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.RemoveTemplateFields(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.RemoveTemplateFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RemoveTemplateFields`: TemplateFields
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.RemoveTemplateFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveTemplateFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RemoveTemplateFieldsRequest**](RemoveTemplateFieldsRequest.md) | The fields to remove from the template's draft. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplateFields**](TemplateFields.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## RenameFolder

> Folder RenameFolder(ctx, folderId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Rename a folder



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	folderId := "folderId_example" // string | The folder's ID.
	body := *openapiclient.NewRenameFolderRequest("Name_example") // RenameFolderRequest | The folder's new name.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.RenameFolder(context.Background(), folderId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.RenameFolder``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RenameFolder`: Folder
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.RenameFolder`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**folderId** | **string** | The folder's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRenameFolderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RenameFolderRequest**](RenameFolderRequest.md) | The folder's new name. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Folder**](Folder.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ReorderTemplateFields

> TemplateFields ReorderTemplateFields(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Reorder a template's fields



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewReorderTemplateFieldsRequest([]int32{int32(123)}) // ReorderTemplateFieldsRequest | The new order of the fields in the template's draft.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ReorderTemplateFields(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ReorderTemplateFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReorderTemplateFields`: TemplateFields
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ReorderTemplateFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiReorderTemplateFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ReorderTemplateFieldsRequest**](ReorderTemplateFieldsRequest.md) | The new order of the fields in the template's draft. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplateFields**](TemplateFields.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ReplyToSupportTicket

> SupportTicketReply ReplyToSupportTicket(ctx, ticketId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Reply to a support ticket



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	ticketId := "ticketId_example" // string | The support ticket's ID.
	body := *openapiclient.NewReplyToSupportTicketRequest("Body_example") // ReplyToSupportTicketRequest | A message to add to the ticket. Never include secrets, credentials or your users' data.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ReplyToSupportTicket(context.Background(), ticketId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ReplyToSupportTicket``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReplyToSupportTicket`: SupportTicketReply
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ReplyToSupportTicket`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ticketId** | **string** | The support ticket's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiReplyToSupportTicketRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ReplyToSupportTicketRequest**](ReplyToSupportTicketRequest.md) | A message to add to the ticket. Never include secrets, credentials or your users' data. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SupportTicketReply**](SupportTicketReply.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## RestoreTemplateVersion

> Template RestoreTemplateVersion(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Restore a template version



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewRestoreTemplateVersionRequest("Version_example") // RestoreTemplateVersionRequest | The version to restore.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.RestoreTemplateVersion(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.RestoreTemplateVersion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreTemplateVersion`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.RestoreTemplateVersion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreTemplateVersionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**RestoreTemplateVersionRequest**](RestoreTemplateVersionRequest.md) | The version to restore. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## RotatePages

> Job RotatePages(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Rotate pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewRotatePagesRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}, int32(123)) // RotatePagesRequest | The PDF, and the pages to rotate.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.RotatePages(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.RotatePages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RotatePages`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.RotatePages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRotatePagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RotatePagesRequest**](RotatePagesRequest.md) | The PDF, and the pages to rotate. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendAccountEmailActionTestEmail

> EmailActionTestEmail SendAccountEmailActionTestEmail(ctx, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Send a test email for an account email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailActionId := "emailActionId_example" // string | The account email action's ID.
	body := *openapiclient.NewSendAccountEmailActionTestEmailRequest() // SendAccountEmailActionTestEmailRequest | Which template the test email is for. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendAccountEmailActionTestEmail(context.Background(), emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendAccountEmailActionTestEmail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendAccountEmailActionTestEmail`: EmailActionTestEmail
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendAccountEmailActionTestEmail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailActionId** | **string** | The account email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendAccountEmailActionTestEmailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**SendAccountEmailActionTestEmailRequest**](SendAccountEmailActionTestEmailRequest.md) | Which template the test email is for. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailActionTestEmail**](EmailActionTestEmail.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendAccountSlackNotificationTestMessage

> SlackNotificationTestMessage SendAccountSlackNotificationTestMessage(ctx, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()

Send a test message for an account Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	slackNotificationId := "slackNotificationId_example" // string | The account Slack notification's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendAccountSlackNotificationTestMessage(context.Background(), slackNotificationId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendAccountSlackNotificationTestMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendAccountSlackNotificationTestMessage`: SlackNotificationTestMessage
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendAccountSlackNotificationTestMessage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**slackNotificationId** | **string** | The account Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendAccountSlackNotificationTestMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotificationTestMessage**](SlackNotificationTestMessage.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendEmailActionTestEmail

> EmailActionTestEmail SendEmailActionTestEmail(ctx, templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()

Send a test email



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The email action's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendEmailActionTestEmail(context.Background(), templateId, emailActionId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendEmailActionTestEmail``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendEmailActionTestEmail`: EmailActionTestEmail
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendEmailActionTestEmail`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendEmailActionTestEmailRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailActionTestEmail**](EmailActionTestEmail.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendSignatureRequest

> SignatureRequest SendSignatureRequest(ctx, signatureRequestId).IdempotencyKey(idempotencyKey).Execute()

Send a signature request



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	signatureRequestId := "srq_1234567890abcdef01" // string | The signature request's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendSignatureRequest(context.Background(), signatureRequestId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendSignatureRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSignatureRequest`: SignatureRequest
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendSignatureRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signatureRequestId** | **string** | The signature request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendSignatureRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SignatureRequest**](SignatureRequest.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendSlackNotificationTestMessage

> SlackNotificationTestMessage SendSlackNotificationTestMessage(ctx, templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()

Send a test Slack message



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The Slack notification's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendSlackNotificationTestMessage(context.Background(), templateId, slackNotificationId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendSlackNotificationTestMessage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSlackNotificationTestMessage`: SlackNotificationTestMessage
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendSlackNotificationTestMessage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiSendSlackNotificationTestMessageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotificationTestMessage**](SlackNotificationTestMessage.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SendSupportFeedback

> SupportFeedback SendSupportFeedback(ctx).Body(body).IdempotencyKey(idempotencyKey).Execute()

Send feedback



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewSendSupportFeedbackRequest("Title_example", openapiclient.SupportReportKind("bug"), "Description_example") // SendSupportFeedbackRequest | Something about DocSpring that got in the way while the work still got done. Never include secrets, credentials or your users' data.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SendSupportFeedback(context.Background()).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SendSupportFeedback``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SendSupportFeedback`: SupportFeedback
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SendSupportFeedback`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSendSupportFeedbackRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SendSupportFeedbackRequest**](SendSupportFeedbackRequest.md) | Something about DocSpring that got in the way while the work still got done. Never include secrets, credentials or your users' data. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SupportFeedback**](SupportFeedback.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## SplitPdf

> Job SplitPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Split a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewSplitPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}) // SplitPdfRequest | The PDF to split, and where to split it. A job makes at most 100 files.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.SplitPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.SplitPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SplitPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.SplitPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSplitPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**SplitPdfRequest**](SplitPdfRequest.md) | The PDF to split, and where to split it. A job makes at most 100 files. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## TestAuthentication

> AuthenticationCheck TestAuthentication(ctx).Execute()

Test authentication



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.TestAuthentication(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.TestAuthentication``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TestAuthentication`: AuthenticationCheck
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.TestAuthentication`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTestAuthenticationRequest struct via the builder pattern


### Return type

[**AuthenticationCheck**](AuthenticationCheck.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateAccountEmailAction

> EmailAction UpdateAccountEmailAction(ctx, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update an account email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailActionId := "emailActionId_example" // string | The account email action's ID.
	body := *openapiclient.NewUpdateAccountEmailActionRequest() // UpdateAccountEmailActionRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateAccountEmailAction(context.Background(), emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateAccountEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAccountEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateAccountEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailActionId** | **string** | The account email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAccountEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateAccountEmailActionRequest**](UpdateAccountEmailActionRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateAccountSlackNotification

> SlackNotification UpdateAccountSlackNotification(ctx, slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update an account Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	slackNotificationId := "slackNotificationId_example" // string | The account Slack notification's ID.
	body := *openapiclient.NewUpdateAccountSlackNotificationRequest() // UpdateAccountSlackNotificationRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateAccountSlackNotification(context.Background(), slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateAccountSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAccountSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateAccountSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**slackNotificationId** | **string** | The account Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAccountSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateAccountSlackNotificationRequest**](UpdateAccountSlackNotificationRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateEmailAction

> EmailAction UpdateEmailAction(ctx, templateId, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update an email action



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The email action's ID.
	body := *openapiclient.NewUpdateEmailActionRequest() // UpdateEmailActionRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateEmailAction(context.Background(), templateId, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateEmailAction``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEmailAction`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateEmailAction`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The email action's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEmailActionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UpdateEmailActionRequest**](UpdateEmailActionRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateEmailActionCustomization

> EmailAction UpdateEmailActionCustomization(ctx, templateId, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Customize an account email action for a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	emailActionId := "emailActionId_example" // string | The ID of one of your account's email actions that sends for the template.
	body := *openapiclient.NewUpdateEmailActionCustomizationRequest() // UpdateEmailActionCustomizationRequest | The template's changes to the account email action, replacing any it had. Each setting you send is changed for this template, and the ones you leave out follow the account email action. `enabled: false` stops it sending for this template; left out, it sends.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateEmailActionCustomization(context.Background(), templateId, emailActionId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateEmailActionCustomization``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateEmailActionCustomization`: EmailAction
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateEmailActionCustomization`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**emailActionId** | **string** | The ID of one of your account's email actions that sends for the template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateEmailActionCustomizationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UpdateEmailActionCustomizationRequest**](UpdateEmailActionCustomizationRequest.md) | The template's changes to the account email action, replacing any it had. Each setting you send is changed for this template, and the ones you leave out follow the account email action. `enabled: false` stops it sending for this template; left out, it sends. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailAction**](EmailAction.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateSignatureRequest

> SignatureRequest UpdateSignatureRequest(ctx, signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update a signature request



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	signatureRequestId := "srq_1234567890abcdef01" // string | The signature request's ID.
	body := *openapiclient.NewUpdateSignatureRequestRequest() // UpdateSignatureRequestRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateSignatureRequest(context.Background(), signatureRequestId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateSignatureRequest``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSignatureRequest`: SignatureRequest
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateSignatureRequest`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**signatureRequestId** | **string** | The signature request's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSignatureRequestRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateSignatureRequestRequest**](UpdateSignatureRequestRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SignatureRequest**](SignatureRequest.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateSlackNotification

> SlackNotification UpdateSlackNotification(ctx, templateId, slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update a Slack notification



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The Slack notification's ID.
	body := *openapiclient.NewUpdateSlackNotificationRequest() // UpdateSlackNotificationRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateSlackNotification(context.Background(), templateId, slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateSlackNotification``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSlackNotification`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateSlackNotification`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The Slack notification's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSlackNotificationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UpdateSlackNotificationRequest**](UpdateSlackNotificationRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateSlackNotificationCustomization

> SlackNotification UpdateSlackNotificationCustomization(ctx, templateId, slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Customize an account Slack notification for a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "templateId_example" // string | The template's ID.
	slackNotificationId := "slackNotificationId_example" // string | The ID of one of your account's Slack notifications that posts for the template.
	body := *openapiclient.NewUpdateSlackNotificationCustomizationRequest() // UpdateSlackNotificationCustomizationRequest | The template's changes to the account Slack notification, replacing any it had. Each setting you send is changed for this template, and the ones you leave out follow the account Slack notification. `enabled: false` stops it posting for this template; left out, it posts.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateSlackNotificationCustomization(context.Background(), templateId, slackNotificationId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateSlackNotificationCustomization``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateSlackNotificationCustomization`: SlackNotification
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateSlackNotificationCustomization`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 
**slackNotificationId** | **string** | The ID of one of your account's Slack notifications that posts for the template. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateSlackNotificationCustomizationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**UpdateSlackNotificationCustomizationRequest**](UpdateSlackNotificationCustomizationRequest.md) | The template's changes to the account Slack notification, replacing any it had. Each setting you send is changed for this template, and the ones you leave out follow the account Slack notification. `enabled: false` stops it posting for this template; left out, it posts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SlackNotification**](SlackNotification.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateTemplate

> Template UpdateTemplate(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update a template



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewUpdateTemplateRequest() // UpdateTemplateRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateTemplate(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateTemplate`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateTemplateRequest**](UpdateTemplateRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateTemplateDocument

> Template UpdateTemplateDocument(ctx, templateId).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Replace a template's document



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewUpdateTemplateDocumentRequest() // UpdateTemplateDocumentRequest | The new PDF, or a Word template's new Word document, as one of `cache_id`, `document_url` and `document_base64`.
	wait := true // bool | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateTemplateDocument(context.Background(), templateId).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateTemplateDocument``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTemplateDocument`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateTemplateDocument`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTemplateDocumentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateTemplateDocumentRequest**](UpdateTemplateDocumentRequest.md) | The new PDF, or a Word template's new Word document, as one of `cache_id`, `document_url` and `document_base64`. | 
 **wait** | **bool** | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateTemplateFields

> TemplateFields UpdateTemplateFields(ctx, templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update a template's fields



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewUpdateTemplateFieldsRequest([]openapiclient.FieldInput{*openapiclient.NewFieldInput()}) // UpdateTemplateFieldsRequest | The fields to change in the template's draft.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateTemplateFields(context.Background(), templateId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateTemplateFields``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateTemplateFields`: TemplateFields
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateTemplateFields`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateTemplateFieldsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateTemplateFieldsRequest**](UpdateTemplateFieldsRequest.md) | The fields to change in the template's draft. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**TemplateFields**](TemplateFields.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UpdateWebhook

> Webhook UpdateWebhook(ctx, webhookId).Body(body).IdempotencyKey(idempotencyKey).Execute()

Update a webhook



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	webhookId := "webhookId_example" // string | The webhook's ID.
	body := *openapiclient.NewUpdateWebhookRequest() // UpdateWebhookRequest | The settings to change. Properties left out keep their values.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UpdateWebhook(context.Background(), webhookId).Body(body).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UpdateWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateWebhook`: Webhook
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UpdateWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**webhookId** | **string** | The webhook's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateWebhookRequest**](UpdateWebhookRequest.md) | The settings to change. Properties left out keep their values. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Webhook**](Webhook.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UploadTemplate

> Template UploadTemplate(ctx).Document(document).Wait(wait).Name(name).Description(description).ParentFolderId(parentFolderId).AiFieldNamingLanguage(aiFieldNamingLanguage).DetectFields(detectFields).FieldSource(fieldSource).FieldNaming(fieldNaming).FieldLogic(fieldLogic).OutputFormat(outputFormat).IncludeOfficeUseFields(includeOfficeUseFields).SyncFields(syncFields).IdempotencyKey(idempotencyKey).Execute()

Create a template from an uploaded PDF or Word document



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	document := os.NewFile(1234, "some_file") // *os.File | A PDF (for a PDF template) or a Word document (.docx or .odt, for a Word template). A PDF whose XFA form draws its own pages (a dynamic XFA form) makes an XFA Form; to make one from a static XFA form, use POST /templates with `template_type` `xfa_form`. DocSpring converts an OpenDocument text file (.odt) to a Word document after responding: the template's `document.state` is `converting` until then (sync.api hosts wait for it).
	wait := true // bool | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. (optional)
	name := "name_example" // string | The template's name. (optional)
	description := "description_example" // string | The template's description. (optional)
	parentFolderId := "parentFolderId_example" // string | The folder to put the template in. Left out, it's created at the root. (optional)
	aiFieldNamingLanguage := openapiclient.AiFieldNamingLanguage("auto") // AiFieldNamingLanguage | The language AI field setup names fields in: `auto` uses the form's language when it's written in the Latin alphabet without accents, and English otherwise; `english` always uses English; `form_language` uses the form's language and script. Default: your account's template settings. (optional)
	detectFields := true // bool | Set up the PDF's fields as DocSpring's "Automatically detect fields" upload option does: import or detect the fields, name them with AI, and set up conditional logic. `field_source`, `field_naming` and `field_logic` choose how. Default false. `document.page_processing_statuses` and `document.field_logic_status` show how it's going, and `document.state` becomes `processed` once every page's fields are set up. An XFA Form's fields come from its form, so for one `detect_fields` only names them with AI, and the other field setup options don't apply. A dynamic XFA form sent as a `pdf` template becomes an XFA Form: `detect_fields` names its fields with AI unless `field_naming` is `preserve`. (optional)
	fieldSource := openapiclient.FieldSetupSource("auto") // FieldSetupSource | With `detect_fields`, where the fields come from. `auto` (the default) imports the form fields of a fillable PDF and detects the fields of a PDF without them; `pdf_detection` detects the fields from the page layout, even on a fillable PDF; `pdf_form_fields` only imports the PDF's form fields. (optional)
	fieldNaming := openapiclient.FieldSetupNaming("ai") // FieldSetupNaming | With `detect_fields`, how the fields are named. `ai` (the default) names them and sets their types and settings with AI; `preserve` keeps the names of the PDF's form fields, and AI only names the fields it detected. `preserve` needs `field_source` `auto` or `pdf_form_fields`. (optional)
	fieldLogic := openapiclient.FieldSetupLogic("ai") // FieldSetupLogic | With `detect_fields`, whether AI reads the whole form once the fields are named and sets up conditional logic and required fields (`ai`) or not (`none`). Default: your account's template settings. (optional)
	outputFormat := openapiclient.OutputFormat("pdf") // OutputFormat | What each submission of a Word template makes unless its request sets `output_formats`: `docx` (a Word document), `odt` (an OpenDocument file, converted from the Word document) or `pdf`. Required when `document` is a Word document. (optional)
	includeOfficeUseFields := true // bool | With `detect_fields`, whether AI field setup keeps the fields that only the office receiving the form fills in, such as a "For office use only" box (`true`), or leaves them out (`false`). Default: your account's template settings. (optional)
	syncFields := true // bool | Add a field for each value the template's code, Word document or layout reads for the first time, with a type worked out from how it's used. Existing fields keep their settings, and a field you deleted while the code still read the value stays deleted. Default true. Set it to false to manage the fields yourself with the fields endpoints: a form field whose field isn't on the template then fails its submissions and previews. Only for HTML templates, Word templates and page designs. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UploadTemplate(context.Background()).Document(document).Wait(wait).Name(name).Description(description).ParentFolderId(parentFolderId).AiFieldNamingLanguage(aiFieldNamingLanguage).DetectFields(detectFields).FieldSource(fieldSource).FieldNaming(fieldNaming).FieldLogic(fieldLogic).OutputFormat(outputFormat).IncludeOfficeUseFields(includeOfficeUseFields).SyncFields(syncFields).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UploadTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadTemplate`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UploadTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUploadTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **document** | ***os.File** | A PDF (for a PDF template) or a Word document (.docx or .odt, for a Word template). A PDF whose XFA form draws its own pages (a dynamic XFA form) makes an XFA Form; to make one from a static XFA form, use POST /templates with `template_type` `xfa_form`. DocSpring converts an OpenDocument text file (.odt) to a Word document after responding: the template's `document.state` is `converting` until then (sync.api hosts wait for it). | 
 **wait** | **bool** | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. | 
 **name** | **string** | The template's name. | 
 **description** | **string** | The template's description. | 
 **parentFolderId** | **string** | The folder to put the template in. Left out, it's created at the root. | 
 **aiFieldNamingLanguage** | [**AiFieldNamingLanguage**](AiFieldNamingLanguage.md) | The language AI field setup names fields in: `auto` uses the form's language when it's written in the Latin alphabet without accents, and English otherwise; `english` always uses English; `form_language` uses the form's language and script. Default: your account's template settings. | 
 **detectFields** | **bool** | Set up the PDF's fields as DocSpring's "Automatically detect fields" upload option does: import or detect the fields, name them with AI, and set up conditional logic. `field_source`, `field_naming` and `field_logic` choose how. Default false. `document.page_processing_statuses` and `document.field_logic_status` show how it's going, and `document.state` becomes `processed` once every page's fields are set up. An XFA Form's fields come from its form, so for one `detect_fields` only names them with AI, and the other field setup options don't apply. A dynamic XFA form sent as a `pdf` template becomes an XFA Form: `detect_fields` names its fields with AI unless `field_naming` is `preserve`. | 
 **fieldSource** | [**FieldSetupSource**](FieldSetupSource.md) | With `detect_fields`, where the fields come from. `auto` (the default) imports the form fields of a fillable PDF and detects the fields of a PDF without them; `pdf_detection` detects the fields from the page layout, even on a fillable PDF; `pdf_form_fields` only imports the PDF's form fields. | 
 **fieldNaming** | [**FieldSetupNaming**](FieldSetupNaming.md) | With `detect_fields`, how the fields are named. `ai` (the default) names them and sets their types and settings with AI; `preserve` keeps the names of the PDF's form fields, and AI only names the fields it detected. `preserve` needs `field_source` `auto` or `pdf_form_fields`. | 
 **fieldLogic** | [**FieldSetupLogic**](FieldSetupLogic.md) | With `detect_fields`, whether AI reads the whole form once the fields are named and sets up conditional logic and required fields (`ai`) or not (`none`). Default: your account's template settings. | 
 **outputFormat** | [**OutputFormat**](OutputFormat.md) | What each submission of a Word template makes unless its request sets `output_formats`: `docx` (a Word document), `odt` (an OpenDocument file, converted from the Word document) or `pdf`. Required when `document` is a Word document. | 
 **includeOfficeUseFields** | **bool** | With `detect_fields`, whether AI field setup keeps the fields that only the office receiving the form fills in, such as a "For office use only" box (`true`), or leaves them out (`false`). Default: your account's template settings. | 
 **syncFields** | **bool** | Add a field for each value the template's code, Word document or layout reads for the first time, with a type worked out from how it's used. Existing fields keep their settings, and a field you deleted while the code still read the value stays deleted. Default true. Set it to false to manage the fields yourself with the fields endpoints: a form field whose field isn't on the template then fails its submissions and previews. Only for HTML templates, Word templates and page designs. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## UploadTemplateDocument

> Template UploadTemplateDocument(ctx, templateId).Document(document).Wait(wait).ReimportFields(reimportFields).SyncFields(syncFields).IdempotencyKey(idempotencyKey).Execute()

Replace a template's document with an uploaded file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	document := os.NewFile(1234, "some_file") // *os.File | The new PDF, or the new Word document (.docx or .odt) of a Word template.
	wait := true // bool | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. (optional)
	reimportFields := true // bool | Replace all of the template's fields with the fillable fields in the new PDF, once DocSpring has processed it (`document.field_reimport_state`). As on a first upload, the default typeface, font size, bold and color are taken from the PDF's fields; the template's other settings are kept. If the PDF has no fillable fields, the template keeps its fields. A locked template can't re-import its fields. Only for PDF templates: a Word template adds a field for each new tag. (optional)
	syncFields := true // bool | Add a field for each value the template's code, Word document or layout reads for the first time, with a type worked out from how it's used. Existing fields keep their settings, and a field you deleted while the code still read the value stays deleted. Default true. Set it to false to manage the fields yourself with the fields endpoints: a form field whose field isn't on the template then fails its submissions and previews. Only for HTML templates, Word templates and page designs. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.UploadTemplateDocument(context.Background(), templateId).Document(document).Wait(wait).ReimportFields(reimportFields).SyncFields(syncFields).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.UploadTemplateDocument``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UploadTemplateDocument`: Template
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.UploadTemplateDocument`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiUploadTemplateDocumentRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **document** | ***os.File** | The new PDF, or the new Word document (.docx or .odt) of a Word template. | 
 **wait** | **bool** | Wait until the PDF has been processed, a `document_url`'s PDF or Word document downloaded, and an OpenDocument file converted, before responding. Default true on sync.api hosts. | 
 **reimportFields** | **bool** | Replace all of the template's fields with the fillable fields in the new PDF, once DocSpring has processed it (`document.field_reimport_state`). As on a first upload, the default typeface, font size, bold and color are taken from the PDF's fields; the template's other settings are kept. If the PDF has no fillable fields, the template keeps its fields. A locked template can't re-import its fields. Only for PDF templates: a Word template adds a field for each new tag. | 
 **syncFields** | **bool** | Add a field for each value the template's code, Word document or layout reads for the first time, with a type worked out from how it's used. Existing fields keep their settings, and a field you deleted while the code still read the value stays deleted. Default true. Set it to false to manage the fields yourself with the fields endpoints: a form field whose field isn't on the template then fails its submissions and previews. Only for HTML templates, Word templates and page designs. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Template**](Template.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## ValidateSubmission

> SubmissionValidation ValidateSubmission(ctx, templateId).Body(body).Version(version).IdempotencyKey(idempotencyKey).Execute()

Check a submission without creating it



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	templateId := "tpl_1234567890abcdef01" // string | The template's ID.
	body := *openapiclient.NewValidateSubmissionRequest() // ValidateSubmissionRequest | The submission's data and settings.
	version := "latest" // string | The template version to use: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.ValidateSubmission(context.Background(), templateId).Body(body).Version(version).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.ValidateSubmission``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ValidateSubmission`: SubmissionValidation
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.ValidateSubmission`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**templateId** | **string** | The template's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiValidateSubmissionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ValidateSubmissionRequest**](ValidateSubmissionRequest.md) | The submission's data and settings. | 
 **version** | **string** | The template version to use: a published version (`1.2.0`, or `1` for the latest 1.x.x), `latest` (the newest published version, or the draft when none has been published) or `draft`. Default `latest`. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**SubmissionValidation**](SubmissionValidation.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## VerifyEmailDomain

> EmailDomain VerifyEmailDomain(ctx, emailDomainId).IdempotencyKey(idempotencyKey).Execute()

Verify an email domain



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	emailDomainId := "emailDomainId_example" // string | The email domain's ID.
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.VerifyEmailDomain(context.Background(), emailDomainId).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.VerifyEmailDomain``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VerifyEmailDomain`: EmailDomain
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.VerifyEmailDomain`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**emailDomainId** | **string** | The email domain's ID. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVerifyEmailDomainRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**EmailDomain**](EmailDomain.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)


## WatermarkPdf

> Job WatermarkPdf(ctx).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()

Watermark a PDF



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/docspring/docspring-go/v4"
)

func main() {
	body := *openapiclient.NewWatermarkPdfRequest(openapiclient.JobSourceInput{Base64JobSource: openapiclient.NewBase64JobSource("Type_example", "Data_example")}, "Text_example") // WatermarkPdfRequest | The PDF, and the text to put across its pages.
	wait := true // bool | Wait until the job has run before responding. Default true on sync.api hosts. (optional)
	idempotencyKey := "idempotencyKey_example" // string | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ClientAPI.WatermarkPdf(context.Background()).Body(body).Wait(wait).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ClientAPI.WatermarkPdf``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WatermarkPdf`: Job
	fmt.Fprintf(os.Stdout, "Response from `ClientAPI.WatermarkPdf`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiWatermarkPdfRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**WatermarkPdfRequest**](WatermarkPdfRequest.md) | The PDF, and the text to put across its pages. | 
 **wait** | **bool** | Wait until the job has run before responding. Default true on sync.api hosts. | 
 **idempotencyKey** | **string** | A key of your own, such as a UUID, that makes it safe to send this request again: for 24 hours, DocSpring answers a request with the same key from the same API token with the first request's response (and an `Idempotent-Replayed: true` header) instead of processing it again. Send a new key with each new request, and the same key each time you send the same request again, such as after a timeout, a network error or a 5xx. The same key with a different request is a 422 `idempotency_key_reused`. A 409 `idempotency_key_in_use` with a `Retry-After` header means the first request is still being processed: send the request again then. A repeated response is the first one as it was, so its `download_url` links may have expired: use `permanent_url`, or get the record again for new links. | 

### Return type

[**Job**](Job.md)

### Authorization

[api_token_basic](../README.md#install-and-configure)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#methods)
[[Back to Model list]](../README.md#methods)
[[Back to README]](../README.md)

