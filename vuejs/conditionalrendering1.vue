<template>

<div v-if="display">
  <h2 v-if="num === 0">the number is zero </h2>
 <h2 v-else-if="num < 0">the number is negative </h2>
  <h2 v-else-if="num >0">the number is positive </h2>
<h2 v-else>the number is not zero </h2>

 <h2 >vishwas</h2>
 <h2>codevolution</h2>
  <h2 >vue</h2>
  <h2 v-show="showElement">using v-show</h2>
<h2 v-if="showElement">using v-show</h2>
  </div>

 
</template>
<script>
export default {
  name: 'App',
  data () {
    return{
      num: 5,
      display: true,
        showElement: true
    
     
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
