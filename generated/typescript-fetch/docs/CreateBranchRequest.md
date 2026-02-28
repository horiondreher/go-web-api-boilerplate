
# CreateBranchRequest


## Properties

Name | Type
------------ | -------------
`merchantId` | string
`name` | string
`code` | string
`address` | string
`latitude` | number
`longitude` | number

## Example

```typescript
import type { CreateBranchRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "merchantId": null,
  "name": null,
  "code": null,
  "address": null,
  "latitude": null,
  "longitude": null,
} satisfies CreateBranchRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateBranchRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


