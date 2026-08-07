<template>
 
<div v-bind:style="[baseStyleObject, successStyleObject, dangerStyleObject]">sucess Style </div>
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
    },
    baseStyleObject: {
      fontSize:'50px',
      padding:'10px',
    },
    successStyleObject: {
      color: 'green',
      backgroundColr: 'lightgreen',
      border: '1px solid green',
      padding: '20px'
    },
     dangerStyleObject: {
      color: 'darkred',
      backgroundColr: 'red',
      border: '1px solid darkred',
    },
  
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
