# MerchantsApi

All URIs are relative to *http://localhost:8080/api/v1*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createBranch**](MerchantsApi.md#createbranchoperation) | **POST** /branches | Create branch |
| [**createSubscription**](MerchantsApi.md#createsubscriptionoperation) | **POST** /subscriptions | Create subscription |
| [**createMerchant**](MerchantsApi.md#createmerchantoperation) | **POST** /merchants | Create merchant |



## createBranch

> CreateBranchResponse createBranch(createBranchRequest)

Create branch

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateBranchOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateBranchRequest
    createBranchRequest: ...,
  } satisfies CreateBranchOperationRequest;

  try {
    const data = await api.createBranch(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **createBranchRequest** | [CreateBranchRequest](CreateBranchRequest.md) |  | |

### Return type

[**CreateBranchResponse**](CreateBranchResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Branch created |  -  |
| **409** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## createSubscription

> CreateSubscriptionResponse createSubscription(createSubscriptionRequest)

Create subscription

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateSubscriptionOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateSubscriptionRequest
    createSubscriptionRequest: ...,
  } satisfies CreateSubscriptionOperationRequest;

  try {
    const data = await api.createSubscription(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **createSubscriptionRequest** | [CreateSubscriptionRequest](CreateSubscriptionRequest.md) |  | |

### Return type

[**CreateSubscriptionResponse**](CreateSubscriptionResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Subscription created |  -  |
| **409** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## createMerchant

> CreateMerchantResponse createMerchant(createMerchantRequest)

Create merchant

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateMerchantOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateMerchantRequest
    createMerchantRequest: ...,
  } satisfies CreateMerchantOperationRequest;

  try {
    const data = await api.createMerchant(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **createMerchantRequest** | [CreateMerchantRequest](CreateMerchantRequest.md) |  | |

### Return type

[**CreateMerchantResponse**](CreateMerchantResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Merchant created |  -  |
| **409** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

