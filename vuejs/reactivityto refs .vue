<template>
  <h2>{{ name }}</h2>
</template>

<script>
import {ref} from 'vue'
export default {
  name: 'DemoTwo',
  setup() {
    const name = ref('McNtyre')
setTimeout(() => {
    name.value = 'AEW Dynamite'
    console.log(name)
}, 2000);
    return {
        name,
        
    }
  },
}
</script>

<style>

</style>