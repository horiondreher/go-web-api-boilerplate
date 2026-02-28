
# CreateMerchantRequest


## Properties

Name | Type
------------ | -------------
`name` | string
`slug` | string
`logo` | string
`domain` | string
`number` | string
`address` | string
`ntn` | string
`type` | string

## Example

```typescript
import type { CreateMerchantRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "name": null,
  "slug": null,
  "logo": null,
  "domain": null,
  "number": null,
  "address": null,
  "ntn": null,
  "type": null,
} satisfies CreateMerchantRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateMerchantRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


