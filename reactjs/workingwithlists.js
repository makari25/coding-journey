import React from 'react';
import Emp from './emp';

class App extends React.Component {
	state = {
		emps: [
		   {id: 101, name: 'Paul', salary: 5000},
		    {id: 102, name: 'Liv', salary: 2000},
			{id: 103, name: 'Domi', salary: 4000},
			{id: 104, name: 'Ron ', salary: 4000},
			{id: 105, name: 'Cena', salary: 5000},
			{id: 106, name: 'Finn', salary: 4300}
		]
	}	
  render() {
    return (
    <div>
      <table style={{width:'500px', color: 'blue'}}>
		 <tbody>
		 {this.state.emps.map((emp) => (
			     <Emp key={emp.id} salary={emp.salary}>{emp.name}
				 </Emp>
			 ))}				
		 }
		 </tbody>
	 </table>
   </div>
    );
  }

export default App;
