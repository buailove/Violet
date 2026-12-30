package cn.violet.quota;
import android.app.job.*;
public class Daily extends JobService {
 public boolean onStartJob(JobParameters p){new Core(this).send(true);return false;}
 public boolean onStopJob(JobParameters p){return false;}
}
