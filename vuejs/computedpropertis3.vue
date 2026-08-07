<template>
  <div>
   <h2>Fullname- {{firstName}} {{lastName}}</h2>
   <h2>{{name}}</h2>
    <h2>Computed fullname - {{fullName}}</h2>
    <button @mouseover="items.push({id: 4, title:'keyboard', price: 50})">Add item</button>
     <h2>Total -{{items.reduce((total, curr) => (total = total + curr.price), 0)}} </h2>
      <h2>Computed Total- {{total}}</h2>
       <h2>method Total- {{getTotal()}}</h2>
       <input type="text" v-model="country"/> 
       <div v-for="item in items" :key="item.id">
        <h2 v-if="item.price > 60000">{{item.tittle}} {{item.price}}</h2>
        <br/>
        <h2>computed property</h2>
         <h2 v-for="item in expensiveItems" :key="item.id">
         {{item.tittle}} {{item.price}}
         </h2>
   </div>
  
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return{
        firstName:'RATED R',
        lastName: 'INEVITABLE',
        items: [
          {
            id: 1,
            tittle: 'phone',
            price: 67805,
          },
          {
             id: 2,
            tittle: 'tv',
            price: 60000,
          },
           {
             id: 3,
            tittle: 'laptop',
            price: 136000,
          },
        ],
        country: ''
    }
  },
  methods: {
    getTotal() {
      console.log('getTotal Method')
      return this.items.reduce((total, curr) => (total = total + curr.price), 0)
    }
  },
  computed: {
    fullName () {
     
      return '${this.firstName} ${this.lastName}'
    },
    total () {
       console.log('total computed property')
      return this.items.reduce((total, curr) => (total = total + curr.price), 0)

    },
    expensiveItems() {
       return this.items.filter(item => item.price > 100)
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
