public class CharacterClass{
    public static void main(String args[]){
        System.out.println(Character.isLetter('c'));
        System.out.println(Character.isLetter('5'));
        System.out.println(Character.isLowerCase('c'));
        System.out.println(Character.isLowerCase('C'));
        System.out.println(Character.isLowerCase('\n'));
        System.out.println(Character.isLowerCase('\t'));
        System.out.println(Character.toString('c'));
        System.out.println(Character.toString('C'));
    }
}