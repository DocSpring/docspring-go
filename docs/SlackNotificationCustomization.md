# SlackNotificationCustomization

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | **bool** | Whether the account Slack notification posts for this template. It also needs to be on itself (`enabled`). | 
**Customized** | [**[]SlackNotificationSetting**](SlackNotificationSetting.md) | The settings this template changes. The others follow the account Slack notification. | 
**CreatedAt** | **time.Time** | When the template first changed the Slack notification. | 
**UpdatedAt** | **time.Time** | When the template's changes last changed. | 

## Methods

### NewSlackNotificationCustomization

`func NewSlackNotificationCustomization(enabled bool, customized []SlackNotificationSetting, createdAt time.Time, updatedAt time.Time, ) *SlackNotificationCustomization`

NewSlackNotificationCustomization instantiates a new SlackNotificationCustomization object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSlackNotificationCustomizationWithDefaults

`func NewSlackNotificationCustomizationWithDefaults() *SlackNotificationCustomization`

NewSlackNotificationCustomizationWithDefaults instantiates a new SlackNotificationCustomization object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *SlackNotificationCustomization) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SlackNotificationCustomization) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SlackNotificationCustomization) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetCustomized

`func (o *SlackNotificationCustomization) GetCustomized() []SlackNotificationSetting`

GetCustomized returns the Customized field if non-nil, zero value otherwise.

### GetCustomizedOk

`func (o *SlackNotificationCustomization) GetCustomizedOk() (*[]SlackNotificationSetting, bool)`

GetCustomizedOk returns a tuple with the Customized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomized

`func (o *SlackNotificationCustomization) SetCustomized(v []SlackNotificationSetting)`

SetCustomized sets Customized field to given value.


### GetCreatedAt

`func (o *SlackNotificationCustomization) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *SlackNotificationCustomization) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *SlackNotificationCustomization) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *SlackNotificationCustomization) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *SlackNotificationCustomization) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *SlackNotificationCustomization) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


