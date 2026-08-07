public class Multithreading implements Runnable {
    private String message;

    public Multithreading(String message){
        this.message = message;
    }

    public void run(){
        while(true){
            System.out.println(message);
            try {
                Thread.sleep(500); // slow down output
            } catch (InterruptedException e) {
                e.printStackTrace();
            }
        }
    }

    public static void main(String[] args){
        Runnable hello = new Multithreading("Hello");
        Thread thread1 = new Thread(hello);
        thread1.setDaemon(true);
        thread1.setName("hello");
        System.out.println("\nStarting hello thread...");
        thread1.start();

        Runnable bye = new Multithreading("Goodbye");
        Thread thread2 = new Thread(bye);
        thread2.setPriority(Thread.MIN_PRIORITY);
        thread2.setDaemon(true);
        System.out.println("\nStarting goodbye thread...");
        thread2.start();

        try {
            Thread.sleep(3000); // let daemon threads run for a while
        } catch (InterruptedException e) {
            e.printStackTrace();
        }

        System.out.println("\nMain thread exiting...");
    }
}
