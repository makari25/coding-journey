<template>
  <div id="app">
    <Input v-model="name" />
  </div>
</template>

<script>
import InPut from './components/InPut.vue'

export default {
  name: 'App',
  components: {
    InPut
  },
  data() {
    return {
      name: ''
    }
  },
  methods:{},
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-align: center;
  color: #2c3e50;
  margin-top: 60px;
}
</style>
