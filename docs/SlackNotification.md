# SlackNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The Slack notification's ID. | 
**TemplateId** | **NullableString** | The ID of the template it belongs to. Null for an account Slack notification, which posts for many templates. | 
**TemplateIds** | **[]string** | For an account Slack notification: the IDs of the templates it posts for. With `folder_ids`, it posts for a template that either list includes. Both empty posts for every template. Always empty for a template's own Slack notification. | 
**FolderIds** | **[]string** | For an account Slack notification: the IDs of folders whose templates it posts for, including the templates in the folders inside them. Always empty for a template's own Slack notification. | 
**Name** | **NullableString** | A name for the Slack notification, shown in the dashboard. Null shows its channel instead. | 
**Enabled** | **bool** | Whether it posts messages. DocSpring turns a Slack notification off after 3 days of failed messages, or straight away when Slack says its webhook no longer works, such as when the channel was archived or the webhook removed. | 
**Channel** | **NullableString** | The Slack channel and workspace it posts to, such as "#errors in Acme", for a Slack notification that was connected with Add to Slack in the dashboard. Null for one that was given a webhook URL. | 
**Events** | [**[]SlackNotificationEvent**](SlackNotificationEvent.md) | The events it posts a message for. Each one is posted when a webhook for the same event would be sent. A new Slack notification posts for `submission.processed` only. | 
**Messages** | **map[string]string** | Your own message for any of the events, by event name, such as `{"submission.failed": "{{ template.name }} failed: {{ submission.error }}"}`. An event without one posts its default message. Each message is a Liquid template with the variables `account.name`, `template.name`, `template.id`, `template.url`, `submission.id`, `submission.url`, `submission.document` ("PDF" or "Word document"), `submission.error` (why a submission failed), `event.name`, the submission's values as `data.&lt;field name&gt;` (`data["field name"]` for a name with spaces) and its metadata as `metadata.&lt;key&gt;`. A signature request's events also have `signer.name`, `signer.email` and `signer.description`, such as "Ada Lovelace (ada@example.com)". The text is Slack's mrkdwn, so it can use `*bold*` and `&lt;url|text&gt;` links. Every value a variable prints is escaped, so it shows as text and never as a mention or a link. Sending `messages` replaces all of them. | 
**IncludeLinks** | **bool** | Whether each message has links under it to the submission in the dashboard, and to its files once they're generated. True for a new Slack notification. | 
**SubmissionType** | [**SlackNotificationSubmissionType**](SlackNotificationSubmissionType.md) | Which submissions post messages: `live`, `test` or `all`. A new Slack notification posts for `live` submissions. | 
**FailureNotificationsEnabled** | **bool** | Whether the account's owner gets an email when the Slack notification's messages keep failing. | 
**ConsecutiveFailures** | **int32** | How many messages in a row have failed. | 
**FailingSince** | **NullableTime** | When the current run of failures started. Null when the last message was posted. | 
**LastFailureAt** | **NullableTime** | When a message last failed. | 
**LastFailureMessage** | **NullableString** | Why the last failed message failed. | 
**DisabledAt** | **NullableTime** | When the Slack notification was turned off. Null while it is on. | 
**DisabledReason** | **NullableString** | Why DocSpring turned the Slack notification off, such as after 3 days of failed messages or a webhook that Slack says no longer works. | 
**Customization** | [**NullableSlackNotificationCustomization**](SlackNotificationCustomization.md) | In a template's list of Slack notifications, its changes to an account Slack notification, or null when it changes nothing. The Slack notification's settings are then the ones it posts with for that template. Null everywhere else. | 
**CreatedAt** | **time.Time** | When the Slack notification was created. | 
**UpdatedAt** | **time.Time** | When the Slack notification was last changed. | 

## Methods

### NewSlackNotification

`func NewSlackNotification(id string, templateId NullableString, templateIds []string, folderIds []string, name NullableString, enabled bool, channel NullableString, events []SlackNotificationEvent, messages map[string]string, includeLinks bool, submissionType SlackNotificationSubmissionType, failureNotificationsEnabled bool, consecutiveFailures int32, failingSince NullableTime, lastFailureAt NullableTime, lastFailureMessage NullableString, disabledAt NullableTime, disabledReason NullableString, customization NullableSlackNotificationCustomization, createdAt time.Time, updatedAt time.Time, ) *SlackNotification`

NewSlackNotification instantiates a new SlackNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackNotificationWithDefaults

`func NewSlackNotificationWithDefaults() *SlackNotification`

NewSlackNotificationWithDefaults instantiates a new SlackNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SlackNotification) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SlackNotification) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SlackNotification) SetId(v string)`

SetId sets Id field to given value.


### GetTemplateId

`func (o *SlackNotification) GetTemplateId() string`

GetTemplateId returns the TemplateId field if non-nil, zero value otherwise.

### GetTemplateIdOk

`func (o *SlackNotification) GetTemplateIdOk() (*string, bool)`

GetTemplateIdOk returns a tuple with the TemplateId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateId

`func (o *SlackNotification) SetTemplateId(v string)`

SetTemplateId sets TemplateId field to given value.


### SetTemplateIdNil

`func (o *SlackNotification) SetTemplateIdNil(b bool)`

 SetTemplateIdNil sets the value for TemplateId to be an explicit nil

### UnsetTemplateId
`func (o *SlackNotification) UnsetTemplateId()`

UnsetTemplateId ensures that no value is present for TemplateId, not even an explicit nil
### GetTemplateIds

`func (o *SlackNotification) GetTemplateIds() []string`

GetTemplateIds returns the TemplateIds field if non-nil, zero value otherwise.

### GetTemplateIdsOk

`func (o *SlackNotification) GetTemplateIdsOk() (*[]string, bool)`

GetTemplateIdsOk returns a tuple with the TemplateIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateIds

`func (o *SlackNotification) SetTemplateIds(v []string)`

SetTemplateIds sets TemplateIds field to given value.


### GetFolderIds

`func (o *SlackNotification) GetFolderIds() []string`

GetFolderIds returns the FolderIds field if non-nil, zero value otherwise.

### GetFolderIdsOk

`func (o *SlackNotification) GetFolderIdsOk() (*[]string, bool)`

GetFolderIdsOk returns a tuple with the FolderIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFolderIds

`func (o *SlackNotification) SetFolderIds(v []string)`

SetFolderIds sets FolderIds field to given value.


### GetName

`func (o *SlackNotification) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SlackNotification) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SlackNotification) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *SlackNotification) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *SlackNotification) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetEnabled

`func (o *SlackNotification) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SlackNotification) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SlackNotification) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetChannel

`func (o *SlackNotification) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *SlackNotification) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *SlackNotification) SetChannel(v string)`

SetChannel sets Channel field to given value.


### SetChannelNil

`func (o *SlackNotification) SetChannelNil(b bool)`

 SetChannelNil sets the value for Channel to be an explicit nil

### UnsetChannel
`func (o *SlackNotification) UnsetChannel()`

UnsetChannel ensures that no value is present for Channel, not even an explicit nil
### GetEvents

`func (o *SlackNotification) GetEvents() []SlackNotificationEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *SlackNotification) GetEventsOk() (*[]SlackNotificationEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *SlackNotification) SetEvents(v []SlackNotificationEvent)`

SetEvents sets Events field to given value.


### GetMessages

`func (o *SlackNotification) GetMessages() map[string]string`

GetMessages returns the Messages field if non-nil, zero value otherwise.

### GetMessagesOk

`func (o *SlackNotification) GetMessagesOk() (*map[string]string, bool)`

GetMessagesOk returns a tuple with the Messages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessages

`func (o *SlackNotification) SetMessages(v map[string]string)`

SetMessages sets Messages field to given value.


### GetIncludeLinks

`func (o *SlackNotification) GetIncludeLinks() bool`

GetIncludeLinks returns the IncludeLinks field if non-nil, zero value otherwise.

### GetIncludeLinksOk

`func (o *SlackNotification) GetIncludeLinksOk() (*bool, bool)`

GetIncludeLinksOk returns a tuple with the IncludeLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeLinks

`func (o *SlackNotification) SetIncludeLinks(v bool)`

SetIncludeLinks sets IncludeLinks field to given value.


### GetSubmissionType

`func (o *SlackNotification) GetSubmissionType() SlackNotificationSubmissionType`

GetSubmissionType returns the SubmissionType field if non-nil, zero value otherwise.

### GetSubmissionTypeOk

`func (o *SlackNotification) GetSubmissionTypeOk() (*SlackNotificationSubmissionType, bool)`

GetSubmissionTypeOk returns a tuple with the SubmissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmissionType

`func (o *SlackNotification) SetSubmissionType(v SlackNotificationSubmissionType)`

SetSubmissionType sets SubmissionType field to given value.


### GetFailureNotificationsEnabled

`func (o *SlackNotification) GetFailureNotificationsEnabled() bool`

GetFailureNotificationsEnabled returns the FailureNotificationsEnabled field if non-nil, zero value otherwise.

### GetFailureNotificationsEnabledOk

`func (o *SlackNotification) GetFailureNotificationsEnabledOk() (*bool, bool)`

GetFailureNotificationsEnabledOk returns a tuple with the FailureNotificationsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureNotificationsEnabled

`func (o *SlackNotification) SetFailureNotificationsEnabled(v bool)`

SetFailureNotificationsEnabled sets FailureNotificationsEnabled field to given value.


### GetConsecutiveFailures

`func (o *SlackNotification) GetConsecutiveFailures() int32`

GetConsecutiveFailures returns the ConsecutiveFailures field if non-nil, zero value otherwise.

### GetConsecutiveFailuresOk

`func (o *SlackNotification) GetConsecutiveFailuresOk() (*int32, bool)`

GetConsecutiveFailuresOk returns a tuple with the ConsecutiveFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsecutiveFailures

`func (o *SlackNotification) SetConsecutiveFailures(v int32)`

SetConsecutiveFailures sets ConsecutiveFailures field to given value.


### GetFailingSince

`func (o *SlackNotification) GetFailingSince() time.Time`

GetFailingSince returns the FailingSince field if non-nil, zero value otherwise.

### GetFailingSinceOk

`func (o *SlackNotification) GetFailingSinceOk() (*time.Time, bool)`

GetFailingSinceOk returns a tuple with the FailingSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailingSince

`func (o *SlackNotification) SetFailingSince(v time.Time)`

SetFailingSince sets FailingSince field to given value.


### SetFailingSinceNil

`func (o *SlackNotification) SetFailingSinceNil(b bool)`

 SetFailingSinceNil sets the value for FailingSince to be an explicit nil

### UnsetFailingSince
`func (o *SlackNotification) UnsetFailingSince()`

UnsetFailingSince ensures that no value is present for FailingSince, not even an explicit nil
### GetLastFailureAt

`func (o *SlackNotification) GetLastFailureAt() time.Time`

GetLastFailureAt returns the LastFailureAt field if non-nil, zero value otherwise.

### GetLastFailureAtOk

`func (o *SlackNotification) GetLastFailureAtOk() (*time.Time, bool)`

GetLastFailureAtOk returns a tuple with the LastFailureAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFailureAt

`func (o *SlackNotification) SetLastFailureAt(v time.Time)`

SetLastFailureAt sets LastFailureAt field to given value.


### SetLastFailureAtNil

`func (o *SlackNotification) SetLastFailureAtNil(b bool)`

 SetLastFailureAtNil sets the value for LastFailureAt to be an explicit nil

### UnsetLastFailureAt
`func (o *SlackNotification) UnsetLastFailureAt()`

UnsetLastFailureAt ensures that no value is present for LastFailureAt, not even an explicit nil
### GetLastFailureMessage

`func (o *SlackNotification) GetLastFailureMessage() string`

GetLastFailureMessage returns the LastFailureMessage field if non-nil, zero value otherwise.

### GetLastFailureMessageOk

`func (o *SlackNotification) GetLastFailureMessageOk() (*string, bool)`

GetLastFailureMessageOk returns a tuple with the LastFailureMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFailureMessage

`func (o *SlackNotification) SetLastFailureMessage(v string)`

SetLastFailureMessage sets LastFailureMessage field to given value.


### SetLastFailureMessageNil

`func (o *SlackNotification) SetLastFailureMessageNil(b bool)`

 SetLastFailureMessageNil sets the value for LastFailureMessage to be an explicit nil

### UnsetLastFailureMessage
`func (o *SlackNotification) UnsetLastFailureMessage()`

UnsetLastFailureMessage ensures that no value is present for LastFailureMessage, not even an explicit nil
### GetDisabledAt

`func (o *SlackNotification) GetDisabledAt() time.Time`

GetDisabledAt returns the DisabledAt field if non-nil, zero value otherwise.

### GetDisabledAtOk

`func (o *SlackNotification) GetDisabledAtOk() (*time.Time, bool)`

GetDisabledAtOk returns a tuple with the DisabledAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledAt

`func (o *SlackNotification) SetDisabledAt(v time.Time)`

SetDisabledAt sets DisabledAt field to given value.


### SetDisabledAtNil

`func (o *SlackNotification) SetDisabledAtNil(b bool)`

 SetDisabledAtNil sets the value for DisabledAt to be an explicit nil

### UnsetDisabledAt
`func (o *SlackNotification) UnsetDisabledAt()`

UnsetDisabledAt ensures that no value is present for DisabledAt, not even an explicit nil
### GetDisabledReason

`func (o *SlackNotification) GetDisabledReason() string`

GetDisabledReason returns the DisabledReason field if non-nil, zero value otherwise.

### GetDisabledReasonOk

`func (o *SlackNotification) GetDisabledReasonOk() (*string, bool)`

GetDisabledReasonOk returns a tuple with the DisabledReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledReason

`func (o *SlackNotification) SetDisabledReason(v string)`

SetDisabledReason sets DisabledReason field to given value.


### SetDisabledReasonNil

`func (o *SlackNotification) SetDisabledReasonNil(b bool)`

 SetDisabledReasonNil sets the value for DisabledReason to be an explicit nil

### UnsetDisabledReason
`func (o *SlackNotification) UnsetDisabledReason()`

UnsetDisabledReason ensures that no value is present for DisabledReason, not even an explicit nil
### GetCustomization

`func (o *SlackNotification) GetCustomization() SlackNotificationCustomization`

GetCustomization returns the Customization field if non-nil, zero value otherwise.

### GetCustomizationOk

`func (o *SlackNotification) GetCustomizationOk() (*SlackNotificationCustomization, bool)`

GetCustomizationOk returns a tuple with the Customization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomization

`func (o *SlackNotification) SetCustomization(v SlackNotificationCustomization)`

SetCustomization sets Customization field to given value.


### SetCustomizationNil

`func (o *SlackNotification) SetCustomizationNil(b bool)`

 SetCustomizationNil sets the value for Customization to be an explicit nil

### UnsetCustomization
`func (o *SlackNotification) UnsetCustomization()`

UnsetCustomization ensures that no value is present for Customization, not even an explicit nil
### GetCreatedAt

`func (o *SlackNotification) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SlackNotification) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SlackNotification) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *SlackNotification) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *SlackNotification) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *SlackNotification) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


