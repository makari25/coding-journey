<template>
  <h2 v-bind:class="isSoldout ? 'sold-out' : 'new'" class="underline">isSoldout ? movie</h2>
   
</template>
<script>
export default {
  name: 'App',
  data () {
    return{
    status: 'success',
    isPromoted:true,
    isSoldout: true,
  
    };
  },
};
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
.underline {
  text-decoration: underline;
}
.promoted {
  font-style: italic;
}
.new {
  color:olivedrab;
}
.sold-out {
  color:red;
}
</style>
