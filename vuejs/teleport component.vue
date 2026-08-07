<template>
  <div>
    <teleport to="#UserPortal-root">
    <UserPortal />
    </teleport>
  </div>
</template>

<script>
import UserPortal from './components/UserPortal.vue'

export default {
  name: 'App',
  components: {
    UserPortal
  },
  data() {
    return {

    }
  }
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
