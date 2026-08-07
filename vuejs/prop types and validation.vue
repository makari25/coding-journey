<template>
  <div>
   <UserArticle id="my-article" title="UserArticle Tittle" :likes="50" :isPublished="true"/>  
   
  </div>
</template>

<script>
import UserArticle from './components/UserArticle.vue'
export default {
  name: 'App',
  components: { 
    UserArticle,

  },
  data () {
    return{
      name: 'Logan Paul',
      Industry: 'WWe'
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
