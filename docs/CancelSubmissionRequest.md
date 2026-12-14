# CancelSubmissionRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reason** | Pointer to **NullableString** | A sentence or two for the signers, shown as plain text in the email that tells them the request was cancelled. Links in it are broken up, as in an email message. | [optional] 

## Methods

### NewCancelSubmissionRequest

`func NewCancelSubmissionRequest() *CancelSubmissionRequest`

NewCancelSubmissionRequest instantiates a new CancelSubmissionRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCancelSubmissionRequestWithDefaults

`func NewCancelSubmissionRequestWithDefaults() *CancelSubmissionRequest`

NewCancelSubmissionRequestWithDefaults instantiates a new CancelSubmissionRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReason

`func (o *CancelSubmissionRequest) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *CancelSubmissionRequest) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *CancelSubmissionRequest) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *CancelSubmissionRequest) HasReason() bool`

HasReason returns a boolean if a field has been set.

### SetReasonNil

`func (o *CancelSubmissionRequest) SetReasonNil(b bool)`

 SetReasonNil sets the value for Reason to be an explicit nil

### UnsetReason
`func (o *CancelSubmissionRequest) UnsetReason()`

UnsetReason ensures that no value is present for Reason, not even an explicit nil

[[Back to Model list]](../README.md#methods) [[Back to API list]](../README.md#methods) [[Back to README]](../README.md)


