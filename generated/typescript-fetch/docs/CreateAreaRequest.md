
# CreateAreaRequest


## Properties

Name | Type
------------ | -------------
`name` | string
`city` | string
`polygon` | [Array&lt;DeliveryZonePoint&gt;](DeliveryZonePoint.md)

## Example

```typescript
import type { CreateAreaRequest } from ''

// TODO: Update the object below with actual values
const example = {
  "name": null,
  "city": null,
  "polygon": null,
} satisfies CreateAreaRequest

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateAreaRequest
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


