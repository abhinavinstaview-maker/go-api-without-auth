import io.restassured.RestAssured;
import io.restassured.response.Response;
import org.junit.jupiter.api.Test;

public class UserLifecycleFlowTest {

    String baseUrl = "http://localhost:8080";

    @Test
    public void userLifecycleFlow() {

        String name = "FlowUser_" + System.currentTimeMillis();
        String body = "{ \"name\": \"" + name + "\" }";

        // Create user
        Response create = RestAssured
                .given()
                .header("Content-Type","application/json")
                .body(body)
                .post(baseUrl + "/users");

        int userId = create.jsonPath().getInt("id");

        System.out.println("FLOW: User Lifecycle");
        System.out.println("API: POST /users");
        System.out.println("Status Code: " + create.getStatusCode());

        // Get user
        Response get = RestAssured
                .given()
                .get(baseUrl + "/users/" + userId);

        System.out.println("API: GET /users/" + userId);
        System.out.println("Status Code: " + get.getStatusCode());

        // Delete user
        Response delete = RestAssured
                .given()
                .delete(baseUrl + "/users/" + userId);

        System.out.println("API: DELETE /users/" + userId);
        System.out.println("Status Code: " + delete.getStatusCode());

        System.out.println("--------------------------");
    }
}