<template>
  <div>
   
   <h4>App Component text</h4>
   <ChildStyles/>
  </div>
</template>

<script>
import ChildStyles from './components/ChildStyles.vue'

export default {
  name: 'App',
  components: {
    ChildStyles
  }
}
</script>

<style>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-align: center;
  color: #2c3e;
  margin-top: 60px;
}
</style>
