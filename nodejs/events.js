var events = require("events");
var emitter = new events.EventEmitter();

var uid = "nodejs";
var pwd = "tutorialspoint";

emitter.on("addUser", function(user, pass){
    console.log("Added User " + user);
});

//add the user emit an event
emitter.emit("addUser", uid, pwd);

uid = "js";
pwd = "tempfgd";
emitter.emit("addUser", uid, pwd);

var EventEmitter = events.EventEmitter;

var emitter2 = new EventEmitter();
emitter2.on("myEvent", function(){
    console.log("Task 1");
});
emitter2.on("myEvent", function(){
    console.log("Task 2");
});

emitter2.emit("myEvent");
console.log(EventEmitter.listenerCount(emitter2, "myEvent"));