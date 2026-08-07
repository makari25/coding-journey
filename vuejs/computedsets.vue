<template>
  <div>
    <h2>Fullname- {{firstName}} {{lastName}}</h2>
    <h2>{{fullName}}</h2>
    <h2>Computed fullname - {{fullName}}</h2>
    <button @click="changeFullName">change fullname</button>
    <button @mouseover="items.push({id: 4, title:'keyboard', price: 50})">Add item</button>
    <h2>Total -{{items.reduce((total, curr) => (total = total + curr.price), 0)}} </h2>
    <h2>Computed Total- {{total}}</h2>
    <h2>method Total- {{getTotal()}}</h2>
    <input type="text" v-model="country"/> 
    <div v-for="item in items" :key="item.id">
      <template v-if="item.price > 60000">
        <h2>{{item.title}} {{item.price}}</h2>
      </template>
    </div>
    <br/>
    <h2>computed property</h2>
    <h2 v-for="item in expensiveItems" :key="item.id">
      {{item.title}} {{item.price}}
    </h2>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      firstName: 'RATED R',
      lastName: 'INEVITABLE',
      items: [
        {
          id: 1,
          title: 'phone',
          price: 67805,
        },
        {
          id: 2,
          title: 'tv',
          price: 60000,
        },
        {
          id: 3,
          title: 'laptop',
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
    },
    changeFullName() {
      this.fullName = 'Honorary Uce'
    }
  },
  computed: {
    fullName: {
      get() {
        return `${this.firstName} ${this.lastName}`
      },
      set(value) {
        const names = value.split(' ')
        this.firstName = names[0]
        this.lastName = names[1] || ''
      }
    }, 
    total() {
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