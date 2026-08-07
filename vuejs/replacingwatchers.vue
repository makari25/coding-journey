<template>
    <!--Options API-->
    <input type="text" placeholder="Name" v-model="name" />

     <input type="text" placeholder="First Name" v-model="firstName" />
      <input type="text" placeholder="Last Name" v-model="LastName" />

      <input type="text" placeholder="Reactive First Name" v-model="fName" />
      <input type="text" placeholder="Reactive Last Name" v-model="LName" />
       <input type="text" placeholder="Reactive heroName" v-model="heroName" />
</template>

<script>
import { ref, watch, reactive, toRefs } from 'vue'
export default {
    name:'UserWatcher',
    setup() {

        const state = reactive ({
            fName: '',
            lName: '',
            options:{
                heroName:''
            }

        })

      //  watch(
        //    () => {
          //      return{...state } 
            //}, 
              //function(newValue, oldValue){
                //console.log('fName Old value', oldValues.fName)
                //console.log('fName New value', newValues.fName)
                //console.log('lName Old value', oldValues.lName)
                //console.log('lName New value', newValues.lName)
        //})

        watch(
            () => state.options, 
            function (newValue,oldValue) {
            console.log('fname Old value', oldValue)
             console.log('fname New value', newValue)
        },
        {
         deep:true,
        }   
          )
        const firstName = ref('')
        const lastName = ref('Drew');

        watch([firstName, lastName],
             (newValues, oldValues) => {
                console.log('firstName Old value', oldValues[0])
                console.log('firstName New value', newValues[0])
                console.log('lastName Old value', oldValues[1])
                console.log('lastName Old value', newValues[1])
             },
             {
                immediate:true,
             })
            
        return {
            firstName,
            lastName,
            ...toRefs(state)
        }
        },
        data() {
            return {
                name: '',
            
                
            }
        },
        watch: {
            name(newValue, oldValue) {
                console.log('New value', newValue)
                console.log('Old value', oldValue)
            }
        }

}
</script>

<style>

</style>