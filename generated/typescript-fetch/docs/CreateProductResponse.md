
# CreateProductResponse


## Properties

Name | Type
------------ | -------------
`id` | string
`merchantId` | string
`name` | string
`sku` | string
`basePrice` | number

## Example

```typescript
import type { CreateProductResponse } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "merchantId": null,
  "name": null,
  "sku": null,
  "basePrice": null,
} satisfies CreateProductResponse

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateProductResponse
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


