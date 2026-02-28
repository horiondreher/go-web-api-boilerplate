# CartApi

All URIs are relative to *http://localhost:8080/api/v1*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**checkDeliveryAvailability**](CartApi.md#checkdeliveryavailabilityoperation) | **POST** /owner/delivery-availability | Check delivery availability |
| [**createCartItem**](CartApi.md#createcartitemoperation) | **POST** /owner/cart/items | Add item to active cart |
| [**listDeliveryAreas**](CartApi.md#listdeliveryareas) | **GET** /owner/delivery-areas | List delivery areas |
| [**setSessionArea**](CartApi.md#setsessionareaoperation) | **POST** /owner/sessions/{id}/area | Set session area |



## checkDeliveryAvailability

> CheckDeliveryAvailabilityResponse checkDeliveryAvailability(checkDeliveryAvailabilityRequest)

Check delivery availability

### Example

```ts
import {
  Configuration,
  CartApi,
} from '';
import type { CheckDeliveryAvailabilityOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new CartApi();

  const body = {
    // CheckDeliveryAvailabilityRequest
    checkDeliveryAvailabilityRequest: ...,
  } satisfies CheckDeliveryAvailabilityOperationRequest;

  try {
    const data = await api.checkDeliveryAvailability(body);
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
| **checkDeliveryAvailabilityRequest** | [CheckDeliveryAvailabilityRequest](CheckDeliveryAvailabilityRequest.md) |  | |

### Return type

[**CheckDeliveryAvailabilityResponse**](CheckDeliveryAvailabilityResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Delivery availability checked |  -  |
| **401** | API error |  -  |
| **402** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## createCartItem

> CreateCartItemResponse createCartItem(createCartItemRequest)

Add item to active cart

### Example

```ts
import {
  Configuration,
  CartApi,
} from '';
import type { CreateCartItemOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new CartApi();

  const body = {
    // CreateCartItemRequest
    createCartItemRequest: ...,
  } satisfies CreateCartItemOperationRequest;

  try {
    const data = await api.createCartItem(body);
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
| **createCartItemRequest** | [CreateCartItemRequest](CreateCartItemRequest.md) |  | |

### Return type

[**CreateCartItemResponse**](CreateCartItemResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Cart item created |  -  |
| **401** | API error |  -  |
| **409** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listDeliveryAreas

> Array&lt;DeliveryAreaResponse&gt; listDeliveryAreas(city)

List delivery areas

### Example

```ts
import {
  Configuration,
  CartApi,
} from '';
import type { ListDeliveryAreasRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new CartApi();

  const body = {
    // string | Optional city filter (case-insensitive exact match) (optional)
    city: city_example,
  } satisfies ListDeliveryAreasRequest;

  try {
    const data = await api.listDeliveryAreas(body);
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

[**Array&lt;DeliveryAreaResponse&gt;**](DeliveryAreaResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Delivery areas listed |  -  |
| **401** | API error |  -  |
| **402** | API error |  -  |
| **500** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## setSessionArea

> SetSessionAreaResponse setSessionArea(id, setSessionAreaRequest)

Set session area

### Example

```ts
import {
  Configuration,
  CartApi,
} from '';
import type { SetSessionAreaOperationRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new CartApi();

  const body = {
    // string | Session UUID
    id: 38400000-8cf0-11bd-b23e-10b96e4ef00d,
    // SetSessionAreaRequest
    setSessionAreaRequest: ...,
  } satisfies SetSessionAreaOperationRequest;

  try {
    const data = await api.setSessionArea(body);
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
| **id** | `string` | Session UUID | [Defaults to `undefined`] |
| **setSessionAreaRequest** | [SetSessionAreaRequest](SetSessionAreaRequest.md) |  | |

### Return type

[**SetSessionAreaResponse**](SetSessionAreaResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | Session area set |  -  |
| **401** | API error |  -  |
| **402** | API error |  -  |
| **422** | API error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

