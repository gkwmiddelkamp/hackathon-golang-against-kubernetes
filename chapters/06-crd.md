
# Custom CRD

```bash
kubebuilder create api --group custom --version v1alpha1 --kind Employee
```
Choose `y` for both the options `Create Resource` and `Create Controller` and wait until the scaffolding is done.

Now we need to create the CRD manifest for the new `Employee` kind. After every change to the object v1alpha1/Employee we need to run this command.
```bash
# Run first time
make deploy
# Run after first time on every change to the CRD object
make generate
make install
```

> 👉 **Action:**
> inspect the created files in api/custom/v1alpha1 and cmd/main.go for the changes

Add these fields directly above the `Employee struct`, under the line containing
```terminaloutput
// +kubebuilder:subresource:status
```
```go
// +kubebuilder:printcolumn:name="First Name",type=string,JSONPath=`.spec.firstName`
// +kubebuilder:printcolumn:name="Last Name",type=string,JSONPath=`.spec.lastName`
// +kubebuilder:printcolumn:name="Department",type=string,JSONPath=`.spec.department`,priority=1
// +kubebuilder:printcolumn:name="Important",type=boolean,JSONPath=`.spec.important`,priority=1
```

Find the `Foo` field in the `EmployeeSpec struct` and replace it with these fields
```go
// firstName is obvious what it contains
// +optional
FirstName string `json:"firstName,omitempty"`
// lastName is obvious what it contains
// +optional
LastName string `json:"lastName,omitempty"`
// department is obvious what it contains
// +optional
Department string `json:"department,omitempty"`
// important is obvious what it contains
Important  bool    `json:"important,omitempty"`
```

After running the `make` commands to create the DeepCopy and CRD in the cluster, the controller-manager should start and kubectl should have the `employee.custom.hackathon.previder.io` kind available.

```bash
kubectl get crd
```

Or inspect the CRD contents with `kubectl explain employee` and `kubectl explain employee.spec`.

To create an employee, apply the manifest from `assets/employee/manifest.yaml` to the cluster.

> 👉 **Action:**
> run kubect get employee and the -o wide version to see your result

# Use of CRDs
A CRD can just be an administrative resource or have some action depending on it.
We will make sure that for every employee there will be a deployment spun up for that employee.
For important employees, you will get two replicas instead of just the one.

Copy the contents of [assets/employee/employee_controller.go](../assets/employee/employee_controller.go) to the controller manager employee controller code.
> 👉 **Action:**
> Inspect the given code and determine how it works

After the copy, run this command to create the DeepCopy and apply the new RBAC to the cluster
```bash
make generate
make deploy
```

> 👉 **Action:**
> Create a few employees and make some important to see the difference in deployment.
> 
> Try to alter the CRD and code so you can give an image to an employee to run, this can be either just a version of NGinx or an entirely different image.
