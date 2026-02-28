# MerchantsApi

All URIs are relative to *http://localhost:8080/api/v1*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**assignBranchServiceZones**](MerchantsApi.md#assignbranchservicezonesoperation) | **POST** /admin/branches/{id}/service-zones | Assign branch service zones |
| [**createArea**](MerchantsApi.md#createareaoperation) | **POST** /admin/areas | Create area |
| [**createBranch**](MerchantsApi.md#createbranchoperation) | **POST** /admin/branches | Create branch |
| [**createDeliveryArea**](MerchantsApi.md#createdeliveryareaoperation) | **POST** /admin/branches/{id}/delivery-areas | Create delivery area for branch |
| [**createMerchant**](MerchantsApi.md#createmerchantoperation) | **POST** /admin/merchants | Create merchant |
| [**createSubscription**](MerchantsApi.md#createsubscriptionoperation) | **POST** /admin/subscriptions | Create subscription |
| [**createVATRule**](MerchantsApi.md#createvatruleoperation) | **POST** /admin/vat-rules | Create VAT rule |
| [**createZone**](MerchantsApi.md#createzoneoperation) | **POST** /admin/zones | Create zone |
| [**listAreas**](MerchantsApi.md#listareas) | **GET** /admin/areas | List areas |



## assignBranchServiceZones

> AssignBranchServiceZonesResponse assignBranchServiceZones(id, assignBranchServiceZonesRequest)

Assign branch service zones

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { AssignBranchServiceZonesOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // string | Branch UUID
    id: 38400000-8cf0-11bd-b23e-10b96e4ef00d,
    // AssignBranchServiceZonesRequest
    assignBranchServiceZonesRequest: ...,
  } satisfies AssignBranchServiceZonesOperationRequest;

  try {
    const data = await api.assignBranchServiceZones(body);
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
| **id** | `string` | Branch UUID | [Defaults to `undefined`] |
| **assignBranchServiceZonesRequest** | [AssignBranchServiceZonesRequest](AssignBranchServiceZonesRequest.md) |  | |

### Return type

[**AssignBranchServiceZonesResponse**](AssignBranchServiceZonesResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Branch service zones assigned |  -  |
| **401** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## createArea

> CreateAreaResponse createArea(createAreaRequest)

Create area

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateAreaOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateAreaRequest
    createAreaRequest: ...,
  } satisfies CreateAreaOperationRequest;

  try {
    const data = await api.createArea(body);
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
| **createAreaRequest** | [CreateAreaRequest](CreateAreaRequest.md) |  | |

### Return type

[**CreateAreaResponse**](CreateAreaResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Area created |  -  |
| **409** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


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


## createDeliveryArea

> CreateDeliveryAreaResponse createDeliveryArea(id, createDeliveryAreaRequest)

Create delivery area for branch

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateDeliveryAreaOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // string | Branch UUID
    id: 38400000-8cf0-11bd-b23e-10b96e4ef00d,
    // CreateDeliveryAreaRequest
    createDeliveryAreaRequest: ...,
  } satisfies CreateDeliveryAreaOperationRequest;

  try {
    const data = await api.createDeliveryArea(body);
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
| **id** | `string` | Branch UUID | [Defaults to `undefined`] |
| **createDeliveryAreaRequest** | [CreateDeliveryAreaRequest](CreateDeliveryAreaRequest.md) |  | |

### Return type

[**CreateDeliveryAreaResponse**](CreateDeliveryAreaResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Delivery area created |  -  |
| **401** | API error |  -  |
| **402** | API error |  -  |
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


## createVATRule

> CreateVATRuleResponse createVATRule(createVATRuleRequest)

Create VAT rule

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateVATRuleOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateVATRuleRequest
    createVATRuleRequest: ...,
  } satisfies CreateVATRuleOperationRequest;

  try {
    const data = await api.createVATRule(body);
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
| **createVATRuleRequest** | [CreateVATRuleRequest](CreateVATRuleRequest.md) |  | |

### Return type

[**CreateVATRuleResponse**](CreateVATRuleResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | VAT rule created |  -  |
| **401** | API error |  -  |
| **402** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## createZone

> CreateZoneResponse createZone(createZoneRequest)

Create zone

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { CreateZoneOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // CreateZoneRequest
    createZoneRequest: ...,
  } satisfies CreateZoneOperationRequest;

  try {
    const data = await api.createZone(body);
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
| **createZoneRequest** | [CreateZoneRequest](CreateZoneRequest.md) |  | |

### Return type

[**CreateZoneResponse**](CreateZoneResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Zone created |  -  |
| **401** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listAreas

> Array&lt;AreaListItemResponse&gt; listAreas(city)

List areas

### Example

```ts
import {
  Configuration,
  MerchantsApi,
} from '';
import type { ListAreasRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new MerchantsApi();

  const body = {
    // string | Optional city filter (case-insensitive exact match) (optional)
    city: city_example,
  } satisfies ListAreasRequest;

  try {
    const data = await api.listAreas(body);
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
| **city** | `string` | Optional city filter (case-insensitive exact match) | [Optional] [Defaults to `undefined`] |

### Return type

[**Array&lt;AreaListItemResponse&gt;**](AreaListItemResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Areas listed |  -  |
| **500** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

