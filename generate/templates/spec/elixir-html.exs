defmodule {{module}}Web.AppSpecTest do
  use {{module}}Web.ConnCase, async: true

  test "GET / responds with the home page", %{conn: conn} do
    conn = get(conn, ~p"/")
    assert html_response(conn, 200) =~ "Peace of mind from prototype to production"
  end
end
