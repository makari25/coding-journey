interface Sports {
    public void setHomeTeam(String name);
    public void setVisitingTeam(String name);
}
interface Football extends Sports {
    public void homeTeamScored(int points);
    public void visitingTeamScored(int points);
    public void endOfQuarter(int quarter);

    public void overtimePeriod(int i);

    public void endOfPeriod(int i);

    public void homeGoalScored();
}

interface Hockey extends Sports {
    public void homeGoalScored();
    public void endOfPeriod(int period);
    public void overtimePeriod(int ot);
}

class A implements Hockey {
    @Override
    public void setHomeTeam(String name) {
        System.out.println("Home team: " + name);
    }
       @Override
    public void setVisitingTeam(String name) {
        System.out.println("Visiting team: " + name);
    }
          @Override
    public void homeGoalScored() {
        System.out.println("Home team scored a goal!");
    }
       @Override
    public void endOfPeriod(int period) {
        System.out.println("End of period: " + period);
    }
       @Override
    public void overtimePeriod(int ot) {
        System.out.println("Overtime period: " + ot);
    }
}

public class InterfaceExtended {
    public static void main(String[] args) {
        Sports s = new A(); // Upcasting
        s.setHomeTeam("Sharks");
        s.setVisitingTeam("Penguins");

        // You need to downcast to use Hockey-specific methods
        if (s instanceof Hockey h) {
            h.homeGoalScored();
            h.endOfPeriod(2);
            h.overtimePeriod(1);
        }
        if (s instanceof Football f) {
            f.homeGoalScored();
            f.endOfPeriod(2);
            f.overtimePeriod(1);
        }
    }
}
