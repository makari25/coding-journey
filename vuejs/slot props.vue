<template>
  <div>
    <UserNameList>
      <template v-slot:default="slotProps">
           {{ slotProps.firstName }}   {{ slotProps.lastName }}
      </template>
    </UserNameList>

    <UserNameList>
      <template v-slot:default="slotProps">
           {{ slotProps.lastName }}   {{ slotProps.firstName }}
      </template>
    </UserNameList>

    <UserNameList>
      <template v-slot:default="slotProps">
           {{ slotProps.firstName }}
      </template>
    </UserNameList>
  </div>
</template>

<script>
import UserNameList from './components/UserNameList.vue'

export default {
  name: 'App',
  components: {
    UserNameList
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
