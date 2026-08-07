<template>
 
  <h2 v-bind:style="{
    color: highlightColor,
    'font-size': headerSize + 'px',
  }">Inline style</h2>

</template>
<script>
export default {
  name: 'App',
  data () {
    return{
    status: 'success',
    isPromoted:true,
    isSoldout: true,
    highlightColor: 'orange',
    headerSize: 50,
    headerStyleObject: {
      color: 'orange',
      fontSize: '50px',
      padding: '20px'
    }
  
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
